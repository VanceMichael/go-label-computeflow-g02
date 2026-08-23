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

func TestComputeFlowBatchTransitionRejectsStaleVersion(t *testing.T) {
  f:=testsupport.New(t);r:=domain.StressRun{ID:uuid.NewString(),PortID:f.Port.ID,State:domain.RunRunning,Version:1,StartsAt:f.Now,CreatedBy:f.User.ID,CreatedAt:f.Now};if err:=f.Store.InsertRun(context.Background(),r);err!=nil{t.Fatal(err)};b:=domain.VehicleBatch{ID:uuid.NewString(),RunID:r.ID,ManifestKey:"batch",State:string(domain.VehicleQueued),Version:1,CreatedAt:f.Now};f.Tx(func(ctx context.Context,tx *sql.Tx){if err:=f.Store.InsertBatch(ctx,tx,b);err!=nil{t.Fatal(err)}});var ok bool;f.Tx(func(ctx context.Context,tx *sql.Tx){var err error;ok,err=f.Store.UpdateBatchState(ctx,tx,b.ID,string(domain.VehicleQueued),string(domain.VehicleAssessing),9);if err!=nil{t.Fatal(err)}});if ok{t.Fatal("stale batch transition accepted")}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
