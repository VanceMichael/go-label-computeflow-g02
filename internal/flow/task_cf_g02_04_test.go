package flow_test

import (
  "context"
  "database/sql"
  "errors"
  "github.com/VanceMichael/computeflow/internal/domain"
  "github.com/VanceMichael/computeflow/internal/flow"
  "github.com/VanceMichael/computeflow/internal/testsupport"
  "testing"
)

func TestComputeFlowDoesNotReleaseAlreadyCheckingJob(t *testing.T) {
  f := testsupport.New(t)
  s := flow.New(f.Store)
  r, err := s.CreateRun(context.Background(), f.Port.ID, "precondition", f.User.ID, f.Now); if err != nil { t.Fatal(err) }
  if err := s.StartRun(context.Background(), r, f.Now); err != nil { t.Fatal(err) }; r.State=domain.RunRunning; r.Version=2
  w, err := s.CreateWave(context.Background(), r, 1, []string{"A"}, f.Now); if err != nil { t.Fatal(err) }
  ps, _ := f.Store.ListPassengers(context.Background(), w.ID)
  if _, err := f.Store.DB.Exec("UPDATE passengers SET state='checking' WHERE id=?", ps[0].ID); err != nil { t.Fatal(err) }
  if err := s.ReleaseWave(context.Background(), w, ps, f.Now); err == nil { t.Fatal("checking job was released") }
}
var _ = sql.ErrNoRows
var _ = errors.Is
