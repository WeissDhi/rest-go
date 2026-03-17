package truck

import (
	"database/sql"
	"encoding/json"
)

type AssetRow struct {
	TruckID  int64  `json:"fld_btiid"`
	Qty      int    `json:"qty"`
	Type     string `json:"type"`
	TypeID   int    `json:"type_id"`
	Branch   string `json:"branch"`
	Nopol    string `json:"nopol"`
	BranchID int    `json:"fld_btip05"`
}

type VehicleRow struct {
	Code      string
	TruckID   int64
	Type      string
	TypeID    int
	Status    int
	Order     int64
	Dedicated int
	RentTruck int
	OnRepair  int64
	BranchID  int
	NoDriver  int64
	OrderNo   sql.NullString
	OrderID   sql.NullInt64
	MtnNo     sql.NullString
	MtnID     sql.NullInt64
	Absence   int64
	IMEI      sql.NullString
}

type SummaryRow struct {
	Branch       string `json:"branch"`
	BranchID     int    `json:"branch_id"`
	Type         string `json:"type"`
	TypeID       int    `json:"type_id"`
	Qty          int    `json:"qty"`
	DmgQty       int    `json:"dmg_qty"`
	ServiceQty   int    `json:"service_qty"`
	OrderQty     int    `json:"order_qty"`
	DedicatedQty int    `json:"dedicated_qty"`
	RentTruckQty int    `json:"renttruck_qty"`
	NoDriverQty  int    `json:"nodriver_qty"`
	IdleQty      int    `json:"iddle_qty"`
}

type Response struct {
	Status  int              `json:"status"`
	Error   bool             `json:"error"`
	Message string           `json:"message,omitempty"`
	Asset   []AssetRow       `json:"asset,omitempty"`
	Data    []SummaryRow     `json:"data,omitempty"`
	Detail  []map[string]any `json:"detail,omitempty"`
}

type availabilityUpdate struct {
	TruckID   int64
	Dedicated int
	RentTruck int
	Reg       int
	OrderID   int64
	OrderNo   string
	Dmg       int
	MtnID     int64
	MtnNo     string
	NoDriver  int
}

func (r Response) MarshalJSON() ([]byte, error) {
	type alias Response
	return json.Marshal(alias(r))
}
