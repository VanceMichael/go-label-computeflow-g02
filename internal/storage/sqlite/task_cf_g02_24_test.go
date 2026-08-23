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

func TestComputeFlowOutboxDeliveryRequiresCurrentOwner(t *testing.T) {
  f:=testsupport.New(t);m:=domain.OutboxMessage{ID:uuid.NewString(),PortID:f.Port.ID,EventKey:"event",State:string(domain.OutboxPending),IdempotencyKey:"key",CreatedAt:f.Now};f.Tx(func(ctx context.Context,tx *sql.Tx){if err:=f.Store.InsertOutbox(ctx,tx,m,"{}");err!=nil{t.Fatal(err)}});f.Tx(func(ctx context.Context,tx *sql.Tx){ok,err:=f.Store.ClaimOutbox(ctx,tx,m.ID,"owner-a",f.Now.Add(time.Minute));if err!=nil||!ok{t.Fatalf("%v %v",ok,err)}});var ok bool;f.Tx(func(ctx context.Context,tx *sql.Tx){var err error;ok,err=f.Store.MarkOutbox(ctx,tx,m.ID,"owner-b",f.Now);if err!=nil{t.Fatal(err)}});if ok{t.Fatal("foreign owner delivered")}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
