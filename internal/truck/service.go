package truck

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	defaultCacheTTL            = 30 * time.Second
	defaultCacheStaleTTL       = 5 * time.Minute
	defaultCacheMaxEntries     = 128
	defaultCacheRefreshTimeout = 90 * time.Second
)

type ServiceOptions struct {
	CacheTTL        time.Duration
	CacheStaleTTL   time.Duration
	RefreshTimeout  time.Duration
	CacheMaxEntries int
}

type cacheEntry struct {
	response   Response
	freshUntil time.Time
	staleUntil time.Time
	updatedAt  time.Time
}

type inflightCall struct {
	done     chan struct{}
	response Response
	err      error
}

type Service struct {
	repo            *Repository
	cacheTTL        time.Duration
	cacheStaleTTL   time.Duration
	refreshTimeout  time.Duration
	cacheMaxEntries int

	mu       sync.RWMutex
	cache    map[string]cacheEntry
	inflight map[string]*inflightCall
}

func NewService(repo *Repository, opts ServiceOptions) *Service {
	cacheTTL := opts.CacheTTL
	if cacheTTL <= 0 {
		cacheTTL = defaultCacheTTL
	}

	cacheStaleTTL := opts.CacheStaleTTL
	if cacheStaleTTL <= 0 {
		cacheStaleTTL = defaultCacheStaleTTL
	}
	if cacheStaleTTL < cacheTTL {
		cacheStaleTTL = cacheTTL
	}

	refreshTimeout := opts.RefreshTimeout
	if refreshTimeout <= 0 {
		refreshTimeout = defaultCacheRefreshTimeout
	}

	cacheMaxEntries := opts.CacheMaxEntries
	if cacheMaxEntries <= 0 {
		cacheMaxEntries = defaultCacheMaxEntries
	}

	return &Service{
		repo:            repo,
		cacheTTL:        cacheTTL,
		cacheStaleTTL:   cacheStaleTTL,
		refreshTimeout:  refreshTimeout,
		cacheMaxEntries: cacheMaxEntries,
		cache:           make(map[string]cacheEntry, cacheMaxEntries),
		inflight:        make(map[string]*inflightCall),
	}
}

func (s *Service) GetTruckAvailability(ctx context.Context, location string) (Response, error) {
	key := cacheKey(location)
	now := time.Now()

	if response, ok := s.getFreshCache(now, key); ok {
		return response, nil
	}

	if response, ok := s.getStaleCache(now, key); ok {
		s.refreshInBackground(key, location)
		return response, nil
	}

	return s.loadAndCache(ctx, key, location)
}

func (s *Service) loadFromSource(ctx context.Context, location string) (Response, error) {
	assets, err := s.repo.FetchAssets(ctx, location)
	if err != nil {
		return Response{}, err
	}
	if len(assets) == 0 {
		return Response{
			Status:  http.StatusForbidden,
			Error:   true,
			Message: "Record(s) not found...",
		}, nil
	}

	vehicles, err := s.repo.FetchVehicles(ctx, location)
	if err != nil {
		return Response{}, err
	}

	summaries, updates := buildAvailability(assets, vehicles)
	if err := s.repo.RefreshAvailability(ctx, vehicles, updates); err != nil {
		return Response{}, err
	}

	detail, err := s.repo.FetchDetails(ctx, location)
	if err != nil {
		return Response{}, err
	}

	return Response{
		Status: http.StatusOK,
		Error:  false,
		Asset:  assets,
		Data:   summaries,
		Detail: detail,
	}, nil
}

func (s *Service) loadAndCache(ctx context.Context, key, location string) (Response, error) {
	s.mu.Lock()
	if call, ok := s.inflight[key]; ok {
		s.mu.Unlock()
		select {
		case <-call.done:
			return cloneResponse(call.response), call.err
		case <-ctx.Done():
			return Response{}, ctx.Err()
		}
	}

	call := &inflightCall{done: make(chan struct{})}
	s.inflight[key] = call
	s.mu.Unlock()

	response, err := s.loadFromSource(ctx, location)
	if err == nil {
		s.setCache(key, response)
	}

	s.mu.Lock()
	call.response = response
	call.err = err
	delete(s.inflight, key)
	close(call.done)
	s.mu.Unlock()

	return cloneResponse(response), err
}

func (s *Service) refreshInBackground(key, location string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), s.refreshTimeout)
		defer cancel()
		_, _ = s.loadAndCache(ctx, key, location)
	}()
}

func (s *Service) getFreshCache(now time.Time, key string) (Response, bool) {
	s.mu.RLock()
	entry, ok := s.cache[key]
	s.mu.RUnlock()
	if !ok || !now.Before(entry.freshUntil) {
		return Response{}, false
	}
	return cloneResponse(entry.response), true
}

func (s *Service) getStaleCache(now time.Time, key string) (Response, bool) {
	s.mu.RLock()
	entry, ok := s.cache[key]
	s.mu.RUnlock()
	if !ok || !now.Before(entry.staleUntil) || now.Before(entry.freshUntil) {
		return Response{}, false
	}
	return cloneResponse(entry.response), true
}

func (s *Service) setCache(key string, response Response) {
	now := time.Now()
	entry := cacheEntry{
		response:   cloneResponse(response),
		freshUntil: now.Add(s.cacheTTL),
		staleUntil: now.Add(s.cacheStaleTTL),
		updatedAt:  now,
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.cache[key]; !exists && len(s.cache) >= s.cacheMaxEntries {
		for k, item := range s.cache {
			if now.After(item.staleUntil) {
				delete(s.cache, k)
			}
		}
	}

	if _, exists := s.cache[key]; !exists && len(s.cache) >= s.cacheMaxEntries {
		oldestKey := ""
		var oldestTime time.Time
		for k, item := range s.cache {
			if oldestKey == "" || item.updatedAt.Before(oldestTime) {
				oldestKey = k
				oldestTime = item.updatedAt
			}
		}
		if oldestKey != "" {
			delete(s.cache, oldestKey)
		}
	}

	s.cache[key] = entry
}

func buildAvailability(assets []AssetRow, vehicles []VehicleRow) ([]SummaryRow, []availabilityUpdate) {
	type groupID struct {
		branchID int
		typeID   int
	}

	grouped := make(map[groupID][]VehicleRow, len(assets))
	for _, vehicle := range vehicles {
		key := groupID{branchID: vehicle.BranchID, typeID: vehicle.TypeID}
		grouped[key] = append(grouped[key], vehicle)
	}

	updatesByTruck := make(map[int64]*availabilityUpdate, len(vehicles))
	for _, vehicle := range vehicles {
		updatesByTruck[vehicle.TruckID] = &availabilityUpdate{TruckID: vehicle.TruckID}
	}

	summaries := make([]SummaryRow, 0, len(assets))
	for _, asset := range assets {
		summary := SummaryRow{
			Branch:   asset.Branch,
			BranchID: asset.BranchID,
			Type:     asset.Type,
			TypeID:   asset.TypeID,
			Qty:      asset.Qty,
		}

		for _, vehicle := range grouped[groupID{branchID: asset.BranchID, typeID: asset.TypeID}] {
			update := updatesByTruck[vehicle.TruckID]

			if vehicle.Dedicated > 0 {
				summary.DedicatedQty++
				update.Dedicated = 1
			}

			if vehicle.RentTruck > 0 {
				summary.RentTruckQty++
				update.RentTruck = 1
			}

			if vehicle.Order > 0 && vehicle.Dedicated == 0 && vehicle.RentTruck == 0 {
				summary.OrderQty++
				update.Reg = 1
				if vehicle.OrderID.Valid {
					update.OrderID = vehicle.OrderID.Int64
				}
				if vehicle.OrderNo.Valid {
					update.OrderNo = vehicle.OrderNo.String
				}
			}

			if vehicle.Order == 0 && vehicle.Dedicated == 0 && vehicle.RentTruck == 0 && vehicle.OnRepair > 0 {
				summary.DmgQty++
				update.Dmg = 1
				if vehicle.MtnID.Valid {
					update.MtnID = vehicle.MtnID.Int64
				}
				if vehicle.MtnNo.Valid {
					update.MtnNo = vehicle.MtnNo.String
				}
			}

			if vehicle.Dedicated == 0 && vehicle.RentTruck == 0 && vehicle.Order == 0 && vehicle.OnRepair == 0 && (vehicle.NoDriver == 0 || vehicle.Absence > 0) {
				summary.NoDriverQty++
				update.NoDriver = 1
			}
		}

		summary.IdleQty = asset.Qty - summary.OrderQty - summary.DedicatedQty - summary.DmgQty - summary.NoDriverQty - summary.RentTruckQty
		summaries = append(summaries, summary)
	}

	updates := make([]availabilityUpdate, 0, len(updatesByTruck))
	for _, update := range updatesByTruck {
		updates = append(updates, *update)
	}

	return summaries, updates
}

func cacheKey(location string) string {
	return strings.TrimSpace(location)
}

func cloneResponse(response Response) Response {
	cloned := response

	if response.Asset != nil {
		cloned.Asset = append([]AssetRow(nil), response.Asset...)
	}

	if response.Data != nil {
		cloned.Data = append([]SummaryRow(nil), response.Data...)
	}

	if response.Detail != nil {
		cloned.Detail = make([]map[string]any, len(response.Detail))
		for i, row := range response.Detail {
			if row == nil {
				continue
			}
			copied := make(map[string]any, len(row))
			for key, value := range row {
				copied[key] = value
			}
			cloned.Detail[i] = copied
		}
	}

	return cloned
}

type Handler struct {
	service *Service
	timeout time.Duration
}

func NewHandler(service *Service, timeout time.Duration) *Handler {
	return &Handler{service: service, timeout: timeout}
}

func (h *Handler) GetTruckAvailability(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, Response{Status: http.StatusMethodNotAllowed, Error: true, Message: "method not allowed"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	response, err := h.service.GetTruckAvailability(ctx, r.URL.Query().Get("fld_btloc"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{Status: http.StatusInternalServerError, Error: true, Message: err.Error()})
		return
	}

	statusCode := http.StatusOK
	if response.Status != 0 {
		statusCode = response.Status
	}
	writeJSON(w, statusCode, response)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write json: %v", err)
	}
}
