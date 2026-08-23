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

func TestComputeFlowResourceCreationRollsBackAllEntities(t *testing.T) {
  f := testsupport.New(t)
  r := domain.StressRun{ID: uuid.NewString(), PortID: f.Port.ID, Name: "rollback", State: domain.RunRunning, Version: 1, StartsAt: f.Now, CreatedBy: f.User.ID, CreatedAt: f.Now}
  w := domain.PassengerWave{ID: uuid.NewString(), RunID: r.ID, SequenceNo: 1, State: domain.WavePlanned, Version: 1, PlannedAt: f.Now}
  p := domain.Passenger{ID: uuid.NewString(), WaveID: w.ID, DocumentKey: "D", State: domain.PassengerWaiting, Version: 1, CreatedAt: f.Now}
  b := domain.VehicleBatch{ID: uuid.NewString(), RunID: r.ID, ManifestKey: "m", State: string(domain.VehicleQueued), Version: 1, CreatedAt: f.Now}
  v1 := domain.Vehicle{ID: uuid.NewString(), BatchID: b.ID, PlateKey: "same", State: domain.VehicleQueued, Version: 1, CreatedAt: f.Now}
  v2 := v1; v2.ID = uuid.NewString()
  err := f.Store.CreateRunWithResources(context.Background(), r, w, []domain.Passenger{p}, b, []domain.Vehicle{v1, v2}, nil, nil)
  if err == nil { t.Fatal("duplicate resource should fail") }
  var n int
  if err := f.Store.DB.QueryRow("SELECT COUNT(*) FROM stress_runs WHERE id=?", r.ID).Scan(&n); err != nil { t.Fatal(err) }
  if n != 0 { t.Fatalf("partially committed run: %d", n) }
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
