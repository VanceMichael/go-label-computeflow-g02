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

func TestComputeFlowSummaryPreservesRejectedAttestation(t *testing.T) {
  f:=testsupport.New(t); g:=f.Gate(1); p:=f.Passenger("rejected"); scan:=domain.GateScan{ID:uuid.NewString(),PassengerID:p.ID,GateID:g.ID,Stage:1,State:domain.ScanRejected,Version:1,CreatedAt:f.Now}; f.Tx(func(ctx context.Context,tx *sql.Tx){if err:=f.Store.InsertScan(ctx,tx,scan);err!=nil{t.Fatal(err)}})
  got,err:=gate.NewSummarizer(f.Store).ForPassenger(context.Background(),p.ID);if err!=nil{t.Fatal(err)};if got.Rejected!=1||got.Pending!=0||got.Complete(){t.Fatalf("bad summary %+v",got)}
}
