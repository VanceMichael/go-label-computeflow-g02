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

func TestComputeFlowRunUpdateChecksVersionAtStorageBoundary(t *testing.T) {
  f:=testsupport.New(t);r:=domain.StressRun{ID:uuid.NewString(),PortID:f.Port.ID,Name:"stored",State:domain.RunDraft,Version:1,StartsAt:f.Now,CreatedBy:f.User.ID,CreatedAt:f.Now};if err:=f.Store.InsertRun(context.Background(),r);err!=nil{t.Fatal(err)};ok,err:=f.Store.WithRunUpdate(context.Background(),r.ID,r.PortID,"draft","running",2,f.Now);if err!=nil{t.Fatal(err)};if ok{t.Fatal("storage accepted stale version")}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
