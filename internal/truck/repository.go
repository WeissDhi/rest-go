package truck

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

const assetQuery = `select
	  t0.fld_btiid,
	  count(1) as qty,
	  t1.fld_tyvalnm as type,
	  t0.fld_btiflag as type_id,
	  t2.fld_tyvalnm as branch,
	  group_concat(t0.fld_bticd) as nopol,
	  t0.fld_btip05
	from tbl_bti t0
	left join tbl_tyval t1 on t1.fld_tyvalcd = t0.fld_btiflag and t1.fld_tyid = 19
	left join tbl_tyval t2 on t2.fld_tyvalcd = t0.fld_btip05 and t2.fld_tyid = 21
	where
	  t0.fld_btip45 = 1
	  and t0.fld_bticid in (2,8)
	  and t0.fld_btiflag not in (7,8,9,15,16,17,21,22,26,27,52)
	  and t0.fld_btistat in (1,3,4,7,8,9)
	  and t0.fld_btiflag > 0
	%s
	group by t0.fld_btip05, t0.fld_btiflag
	order by t0.fld_btip05, t0.fld_btiflag`

const vehicleQuery = `select
	  t0.fld_bticd,
	  t0.fld_btiid,
	  t1.fld_tyvalnm as type,
	  t0.fld_btiflag as type_id,
	  t0.fld_btistat,
	  ifnull(t2.fld_btid,0) as order_count,
	  ifnull(if(t10.fld_btp01 > 0 and t11.fld_btip34 = 0,1,0),0) as dedicated,
	  ifnull(if(t10.fld_btp01 > 0 and t11.fld_btip34 = 1,1,0),0) as rent_truck,
	  ifnull(t4.fld_btid,0) + ifnull(t8.fld_btid,0) as on_repair,
	  t0.fld_btip05,
	  ifnull(t3.fld_driverid,0) as nodriver,
	  t2.fld_btno as order_no,
	  t2.fld_btid as order_id,
	  ifnull(t4.fld_btno,t9.fld_btno) as mtn_no,
	  t4.fld_btid as mtn_id,
	  (ifnull(t6.fld_driverabsencedesc,0) + ifnull(t6a.fld_driverabsencedesc,0) + ifnull(t7.fld_driverabsencedesc,0)) as absence,
	  t0.fld_btip24 as imei
	from tbl_bti t0
	left join tbl_tyval t1 on t1.fld_tyvalcd = t0.fld_btiflag and t1.fld_tyid = 19
	left join tbl_truck_order_active t2 on t2.fld_btp12 = t0.fld_btiid
	left join tbl_driver_all t3 on t3.fld_vehicleid = t0.fld_btiid and t3.fld_driverstat != 2
	left join tbl_driver_all t3a on t3a.fld_driverp26 = t0.fld_btiid and t3a.fld_driverstat != 2
	left join tbl_bth_log t4 on t4.fld_baidc = t0.fld_btiid and t4.fld_bttyid = 4 and date_format(t4.fld_btdtso,'%%Y-%%m-%%d') = '0000-00-00' and t4.fld_btp07 != 3
	left join tbl_driver t5 on t5.fld_driverid = t3.fld_driverid
	left join tbl_driverabsence t6 on t6.fld_empid = t5.fld_empid and date_format(t6.fld_driverabsencedt,'%%Y-%%m-%%d') = date_format(now(),'%%Y-%%m-%%d')
	left join tbl_driverabsence t6a on t6a.fld_empid = t3a.fld_empid and date_format(t6a.fld_driverabsencedt,'%%Y-%%m-%%d') = date_format(now(),'%%Y-%%m-%%d')
	left join exim.tbl_driverabsence t7 on t7.fld_empid = t5.fld_empid and date_format(t7.fld_driverabsencedt,'%%Y-%%m-%%d') = date_format(now(),'%%Y-%%m-%%d')
	left join tbl_bti_log t8 on t8.fld_btiid = t0.fld_btiid and t8.fld_btiflag = 7 and t8.fld_btival = 0
	left join tbl_bth_log t9 on t9.fld_btid = t8.fld_btid
	left join tbl_veh_driver t10 on t10.fld_btiid = t0.fld_btiid
	left join tbl_bti t11 on t11.fld_btiid = t10.fld_btp01 and t11.fld_bticid = 14
	where
	  t0.fld_btip45 = 1
	  and t0.fld_bticid in (2,8)
	  and t0.fld_btiflag not in (7,8,9,15,16,17,21,22,26,27,52)
	  and t0.fld_btistat in (1,3,4,7,8,9)
	  and t0.fld_btiflag > 0
	%s
	group by t0.fld_btiid`

const detailQuery = `select
	  t0.*,
	  t1.fld_bticd,
	  concat(y2.fld_areanm, '  ', ' > ', '  ', y3.fld_areanm) as route,
	  t1.fld_btip05,
	  t1.fld_btiflag,
	  t2.fld_gpslat,
	  t2.fld_gpslong,
	  t5.fld_driverstat,
	  t5.fld_empnm as driver,
	  ifnull(t5.fld_driverid,0) + ifnull(t5a.fld_driverid,0) as isdriver,
	  ifnull(t4.fld_poinm,'Undefined') as fld_poinm,
	  timediff(now(),t7.fld_start) as park_time,
	  if(t0.fld_btid > 0, datediff(now(),t9.fld_btdt), '') as order_time,
	  if(t7.fld_id > 0,1,0) as ispark,
	  ifnull(t10.fld_btid,0) > 0 as spk,
	  (ifnull(t8.fld_driverabsencedesc,0) + ifnull(t8a.fld_driverabsencedesc,0) + ifnull(t11.fld_driverabsencedesc,0)) as absence,
	  concat('<a href="http://maps.google.com/maps?q=', t2.fld_gpslat, ',', t2.fld_gpslong, '&t=m">Map</a>') as location
	from tbl_truck_avability t0
	left join tbl_bti t1 on t1.fld_btiid = t0.fld_btiid
	left join gps.tbl_gps_update t2 on t2.fld_imei = t1.fld_btip24
	left join dnxapps.tbl_truck_poi t3 on t3.fld_btiid = t0.fld_btiid
	left join dnxapps.tbl_poi t4 on t4.fld_poiid = t3.fld_poiid
	left join dnxapps.tbl_driver_all t5 on t5.fld_vehicleid = t0.fld_btiid and t5.org = if(t5.org = 2,t1.fld_btiidp,1) and t5.fld_driverstat not in (2)
	left join dnxapps.tbl_driver_all t5a on t5a.fld_driverp26 = t0.fld_btiid and t5a.org = if(t5a.org = 2,t1.fld_btiidp,1) and t5a.fld_driverstat not in (2)
	left join gps.tbl_gps_park t7 on t7.fld_imei = t1.fld_btip24
	left join tbl_driverabsence t8 on t8.fld_empid = t5.fld_empid and date_format(t8.fld_driverabsencedt,'%%Y-%%m-%%d') = date_format(now(),'%%Y-%%m-%%d')
	left join tbl_driverabsence t8a on t8a.fld_empid = t5a.fld_empid and date_format(t8a.fld_driverabsencedt,'%%Y-%%m-%%d') = date_format(now(),'%%Y-%%m-%%d')
	left join dnxapps.tbl_bth_log t9 on t9.fld_btid = t0.fld_btid
	left join tbl_bti_log t10 on t10.fld_btiid = t0.fld_btiid and t10.fld_btiflag = 7 and t10.fld_btival = 0
	left join exim.tbl_driverabsence t11 on t11.fld_empid = t5.fld_empid and date_format(t11.fld_driverabsencedt,'%%Y-%%m-%%d') = date_format(now(),'%%Y-%%m-%%d')
	left join tbl_route x on x.fld_routeid = t9.fld_btp09
	left join tbl_area y2 on y2.fld_areaid = x.fld_routefrom
	left join tbl_area y3 on y3.fld_areaid = x.fld_routeto
	%s
	group by t1.fld_btiid
	order by timediff(now(),t7.fld_start) desc, t9.fld_btdt`

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FetchAssets(ctx context.Context, location string) ([]AssetRow, error) {
	filter, args := branchFilter("t0.fld_btip05", location)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(assetQuery, filter), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assets := make([]AssetRow, 0, 32)
	for rows.Next() {
		var item AssetRow
		if err := rows.Scan(&item.TruckID, &item.Qty, &item.Type, &item.TypeID, &item.Branch, &item.Nopol, &item.BranchID); err != nil {
			return nil, err
		}
		assets = append(assets, item)
	}

	return assets, rows.Err()
}

func (r *Repository) FetchVehicles(ctx context.Context, location string) ([]VehicleRow, error) {
	filter, args := branchFilter("t0.fld_btip05", location)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(vehicleQuery, filter), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles := make([]VehicleRow, 0, 256)
	for rows.Next() {
		var item VehicleRow
		if err := rows.Scan(
			&item.Code,
			&item.TruckID,
			&item.Type,
			&item.TypeID,
			&item.Status,
			&item.Order,
			&item.Dedicated,
			&item.RentTruck,
			&item.OnRepair,
			&item.BranchID,
			&item.NoDriver,
			&item.OrderNo,
			&item.OrderID,
			&item.MtnNo,
			&item.MtnID,
			&item.Absence,
			&item.IMEI,
		); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, item)
	}

	return vehicles, rows.Err()
}

func (r *Repository) RefreshAvailability(ctx context.Context, vehicles []VehicleRow, updates []availabilityUpdate) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, "delete from tbl_truck_avability"); err != nil {
		return err
	}

	orderedIMEIs := uniqueIMEIs(vehicles, true)
	parkedIMEIs := uniqueIMEIs(vehicles, false)

	if err = deleteGPSPark(ctx, tx, orderedIMEIs); err != nil {
		return err
	}
	if err = insertGPSPark(ctx, tx, parkedIMEIs); err != nil {
		return err
	}

	truckIDs := make([]int64, 0, len(vehicles))
	for _, vehicle := range vehicles {
		truckIDs = append(truckIDs, vehicle.TruckID)
	}
	if err = replaceAvailabilityRows(ctx, tx, truckIDs); err != nil {
		return err
	}

	stmt, err := tx.PrepareContext(ctx, `update tbl_truck_avability
		set fld_dedicated = ?,
		    fld_rent_truck = ?,
		    fld_reg = ?,
		    fld_btid = ?,
		    fld_btno = ?,
		    fld_dmg = ?,
		    fld_btid1 = ?,
		    fld_btno1 = ?,
		    fld_nodriver = ?
		where fld_btiid = ?
		limit 1`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, update := range updates {
		if _, err = stmt.ExecContext(
			ctx,
			update.Dedicated,
			update.RentTruck,
			update.Reg,
			update.OrderID,
			update.OrderNo,
			update.Dmg,
			update.MtnID,
			update.MtnNo,
			update.NoDriver,
			update.TruckID,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *Repository) FetchDetails(ctx context.Context, location string) ([]map[string]any, error) {
	filter, args := detailBranchFilter(location)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(detailQuery, filter), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanRowsToMaps(rows)
}

func branchFilter(column, location string) (string, []any) {
	if strings.TrimSpace(location) == "" {
		return "", nil
	}
	return " and " + column + " = ?", []any{location}
}

func detailBranchFilter(location string) (string, []any) {
	if strings.TrimSpace(location) == "" {
		return "", nil
	}
	return " where t1.fld_btip05 = ?", []any{location}
}

func uniqueIMEIs(vehicles []VehicleRow, ordered bool) []string {
	seen := make(map[string]struct{}, len(vehicles))
	values := make([]string, 0, len(vehicles))
	for _, vehicle := range vehicles {
		if !vehicle.IMEI.Valid || strings.TrimSpace(vehicle.IMEI.String) == "" {
			continue
		}
		isOrdered := vehicle.Order > 0
		if ordered != isOrdered {
			continue
		}
		if _, ok := seen[vehicle.IMEI.String]; ok {
			continue
		}
		seen[vehicle.IMEI.String] = struct{}{}
		values = append(values, vehicle.IMEI.String)
	}
	return values
}

func deleteGPSPark(ctx context.Context, tx *sql.Tx, imeis []string) error {
	for _, chunk := range chunkStrings(imeis, 200) {
		placeholders := strings.TrimRight(strings.Repeat("?,", len(chunk)), ",")
		args := make([]any, 0, len(chunk))
		for _, imei := range chunk {
			args = append(args, imei)
		}
		query := "delete from gps.tbl_gps_park where fld_imei in (" + placeholders + ")"
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}
	return nil
}

func insertGPSPark(ctx context.Context, tx *sql.Tx, imeis []string) error {
	for _, chunk := range chunkStrings(imeis, 200) {
		values := make([]string, 0, len(chunk))
		args := make([]any, 0, len(chunk))
		for _, imei := range chunk {
			values = append(values, "(?, now())")
			args = append(args, imei)
		}
		query := "insert ignore into gps.tbl_gps_park(fld_imei, fld_start) values " + strings.Join(values, ",")
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}
	return nil
}

func replaceAvailabilityRows(ctx context.Context, tx *sql.Tx, truckIDs []int64) error {
	for _, chunk := range chunkInt64s(truckIDs, 500) {
		values := make([]string, 0, len(chunk))
		args := make([]any, 0, len(chunk))
		for _, truckID := range chunk {
			values = append(values, "(?)")
			args = append(args, truckID)
		}
		query := "replace into tbl_truck_avability (fld_btiid) values " + strings.Join(values, ",")
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}
	return nil
}

func scanRowsToMaps(rows *sql.Rows) ([]map[string]any, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	result := make([]map[string]any, 0, 256)
	for rows.Next() {
		values := make([]any, len(columns))
		scans := make([]any, len(columns))
		for i := range values {
			scans[i] = &values[i]
		}

		if err := rows.Scan(scans...); err != nil {
			return nil, err
		}

		row := make(map[string]any, len(columns))
		for i, column := range columns {
			row[column] = normalizeDBValue(values[i])
		}
		result = append(result, row)
	}

	return result, rows.Err()
}

func normalizeDBValue(value any) any {
	switch typed := value.(type) {
	case []byte:
		return string(typed)
	case time.Time:
		return typed.Format(time.RFC3339)
	default:
		return typed
	}
}

func chunkStrings(values []string, size int) [][]string {
	if len(values) == 0 {
		return nil
	}
	chunks := make([][]string, 0, (len(values)+size-1)/size)
	for start := 0; start < len(values); start += size {
		end := start + size
		if end > len(values) {
			end = len(values)
		}
		chunks = append(chunks, values[start:end])
	}
	return chunks
}

func chunkInt64s(values []int64, size int) [][]int64 {
	if len(values) == 0 {
		return nil
	}
	chunks := make([][]int64, 0, (len(values)+size-1)/size)
	for start := 0; start < len(values); start += size {
		end := start + size
		if end > len(values) {
			end = len(values)
		}
		chunks = append(chunks, values[start:end])
	}
	return chunks
}
