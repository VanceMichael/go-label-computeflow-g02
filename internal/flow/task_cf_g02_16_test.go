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

func TestComputeFlowSavepointDoesNotCommitFailedWork(t *testing.T) {
  f:=testsupport.New(t);w:=domain.PassengerWave{ID:uuid.NewString(),RunID:uuid.NewString(),SequenceNo:1,State:domain.WavePlanned,Version:1,PlannedAt:f.Now};err:=flow.NewTransaction(f.Store,f.User.ID,"req").WithSavepoint(context.Background(),func(ctx context.Context,tx *sql.Tx)error{if err:=f.Store.InsertWave(ctx,tx,w);err!=nil{return err};return errors.New("downstream")});if err==nil{t.Fatal("failed savepoint accepted")};var n int;if err:=f.Store.DB.QueryRow("SELECT COUNT(*) FROM passenger_waves WHERE id=?",w.ID).Scan(&n);err!=nil{t.Fatal(err)};if n!=0{t.Fatalf("savepoint leaked=%d",n)}
}
var _ = sql.ErrNoRows
var _ = errors.Is
