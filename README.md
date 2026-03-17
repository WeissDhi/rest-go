# Go Truck Availability API

Service ini adalah porting endpoint PHP `getTruckAvailability` ke Go dengan fokus pada:

- query inti tetap setara dengan versi PHP
- connection pooling MySQL yang proper
- batching untuk `gps.tbl_gps_park` dan `tbl_truck_avability`
- agregasi summary dihitung di memory tanpa nested loop antar seluruh dataset
- route kompatibel dengan endpoint lama

## Endpoint

- `GET /MobAppsApi/getTruckAvailability`
- `GET /index.php/MobAppsApi/getTruckAvailability`
- optional query param: `fld_btloc`

## Environment

Default config sudah diisi sesuai data yang diberikan:

- `PORT=8080`
- `DB_HOST=172.17.1.11`
- `DB_PORT=3306`
- `DB_USER=programmer`
- `DB_PASSWORD=algoritma321!`
- `DB_NAME=dnxapps`

Opsional tuning:

- `DB_MAX_OPEN_CONNS=25`
- `DB_MAX_IDLE_CONNS=25`
- `DB_CONN_MAX_LIFETIME=30m`
- `DB_CONN_MAX_IDLE_TIME=5m`
- `DB_QUERY_TIMEOUT=90s`
- `TRUCK_CACHE_TTL=30s`
- `TRUCK_CACHE_STALE_TTL=5m`
- `TRUCK_CACHE_REFRESH_TIMEOUT=90s`
- `TRUCK_CACHE_MAX_ENTRIES=128`

## Run

```powershell
go mod tidy
go run .
```

## Notes

Versi Go ini tetap melakukan side effect yang sama seperti PHP:

- truncate logic via `delete from tbl_truck_avability`
- sync `gps.tbl_gps_park`
- refill `tbl_truck_avability`
- update flag availability per truck

Perubahan utamanya ada di cara eksekusi:

- update dilakukan lewat batching dan prepared statement
- summary dihitung dengan grouping map, bukan nested loop penuh terhadap semua aset dan semua truck