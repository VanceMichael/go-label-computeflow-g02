package sqlite_test

import (
  "context"
  "database/sql"
  "errors"
  "github.com/VanceMichael/computeflow/internal/domain"
  "github.com/VanceMichael/computeflow/internal/storage/sqlite"
  "github.com/VanceMichael/computeflow/internal/testsupport"
  "github.com/google/uuid"
  "testing"
  "time"
)

func TestComputeFlowScanClaimUsesVersion(t *testing.T) {
  f:=testsupport.New(t);g:=f.Gate(1);p:=f.Passenger("claim-version");scan:=domain.GateScan{ID:uuid.NewString(),PassengerID:p.ID,GateID:g.ID,Stage:1,State:domain.ScanPending,Version:4,CreatedAt:f.Now};f.Tx(func(ctx context.Context,tx *sql.Tx){if err:=f.Store.InsertScan(ctx,tx,scan);err!=nil{t.Fatal(err)}});var ok bool;f.Tx(func(ctx context.Context,tx *sql.Tx){var err error;ok,err=f.Store.ClaimScan(ctx,tx,scan.ID,"worker","token",f.Now.Add(time.Minute),1);if err!=nil{t.Fatal(err)}});if ok{t.Fatal("stale claim accepted")}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
