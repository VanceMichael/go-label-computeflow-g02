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

func TestComputeFlowOutboxRecoveryKeepsLiveDeliveryLease(t *testing.T) {
  f:=testsupport.New(t);m:=domain.OutboxMessage{ID:uuid.NewString(),PortID:f.Port.ID,EventKey:"job.completed",State:string(domain.OutboxPending),IdempotencyKey:"idem",CreatedAt:f.Now};f.Tx(func(ctx context.Context,tx *sql.Tx){if err:=f.Store.InsertOutbox(ctx,tx,m,"{}");err!=nil{t.Fatal(err)}});f.Tx(func(ctx context.Context,tx *sql.Tx){ok,err:=f.Store.ClaimOutbox(ctx,tx,m.ID,"sender",f.Now.Add(time.Hour));if err!=nil||!ok{t.Fatalf("%v %v",ok,err)}});var n int64;f.Tx(func(ctx context.Context,tx *sql.Tx){var err error;n,err=f.Store.RequeueExpiredOutbox(ctx,tx,f.Now);if err!=nil{t.Fatal(err)}});if n!=0{t.Fatalf("requeued live=%d",n)}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
