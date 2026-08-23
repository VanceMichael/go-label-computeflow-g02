package gate_test

import (
  "context"
  "database/sql"
  "errors"
  "github.com/VanceMichael/computeflow/internal/domain"
  "github.com/VanceMichael/computeflow/internal/gate"
  "github.com/VanceMichael/computeflow/internal/testsupport"
  "github.com/google/uuid"
  "testing"
)

func TestComputeFlowAttestationClaimRejectsStaleVersion(t *testing.T) {
  f := testsupport.New(t); g := f.Gate(1); p := f.Passenger("stale"); scan := domain.GateScan{ID:uuid.NewString(),PassengerID:p.ID,GateID:g.ID,Stage:1,State:domain.ScanPending,Version:1,CreatedAt:f.Now}
  f.Tx(func(ctx context.Context, tx *sql.Tx) { if err := f.Store.InsertScan(ctx, tx, scan); err != nil { t.Fatal(err) } })
  if _, err := gate.New(f.Store).Claim(context.Background(), scan.ID, "worker", 2, f.Now); !errors.Is(err, domain.ErrConflict) { t.Fatalf("stale claim result=%v", err) }
}
