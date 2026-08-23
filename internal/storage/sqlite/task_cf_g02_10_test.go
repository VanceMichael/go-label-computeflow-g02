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

func TestComputeFlowVehicleTransitionRejectsStaleVersion(t *testing.T) {
  f:=testsupport.New(t);v:=f.Vehicle("version");var ok bool;f.Tx(func(ctx context.Context,tx *sql.Tx){var err error;ok,err=f.Store.UpdateVehicleState(ctx,tx,v.ID,string(domain.VehicleQueued),string(domain.VehicleAssessing),8);if err!=nil{t.Fatal(err)}});if ok{t.Fatal("stale vehicle transition accepted")}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
