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

func TestComputeFlowImportRollsBackWaveWhenParticipantFails(t *testing.T) {
  f:=testsupport.New(t);r:=domain.StressRun{ID:uuid.NewString(),PortID:f.Port.ID,State:domain.RunRunning,Version:1,StartsAt:f.Now,CreatedBy:f.User.ID,CreatedAt:f.Now};if err:=f.Store.InsertRun(context.Background(),r);err!=nil{t.Fatal(err)};_,err:=flow.NewImporter(f.Store).ImportParticipants(context.Background(),r,"batch",[]flow.Participant{{DocumentKey:"A",Institution:"one"},{DocumentKey:"A",Institution:"two"}},f.Now);if err==nil{t.Fatal("duplicate participant accepted")};var n int;if err:=f.Store.DB.QueryRow("SELECT COUNT(*) FROM passenger_waves WHERE run_id=?",r.ID).Scan(&n);err!=nil{t.Fatal(err)};if n!=0{t.Fatalf("wave leaked=%d",n)}
}
var _ = sql.ErrNoRows
var _ = errors.Is
