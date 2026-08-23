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

func TestComputeFlowReleaseRollsBackWaveWhenPassengerSetChanges(t *testing.T) {
  f := testsupport.New(t)
  s := flow.New(f.Store)
  r, err := s.CreateRun(context.Background(), f.Port.ID, "release", f.User.ID, f.Now); if err != nil { t.Fatal(err) }
  if err := s.StartRun(context.Background(), r, f.Now); err != nil { t.Fatal(err) }; r.State = domain.RunRunning; r.Version = 2
  w, err := s.CreateWave(context.Background(), r, 1, []string{"A"}, f.Now); if err != nil { t.Fatal(err) }
  ps, _ := f.Store.ListPassengers(context.Background(), w.ID)
  cmd := flow.ReleaseCommand{RunID:r.ID, WaveID:w.ID, ActorID:f.User.ID, RequestID:uuid.NewString(), Documents:[]string{"A","unexpected"}}
  err = flow.NewTransaction(f.Store, f.User.ID, cmd.RequestID).Run(context.Background(), cmd, w, ps)
  if err == nil { t.Fatal("changed passenger set accepted") }
  var state string; if err := f.Store.DB.QueryRow("SELECT state FROM passenger_waves WHERE id=?", w.ID).Scan(&state); err != nil { t.Fatal(err) }
  if state != "planned" { t.Fatalf("wave leaked state %s", state) }
}
var _ = sql.ErrNoRows
var _ = errors.Is
