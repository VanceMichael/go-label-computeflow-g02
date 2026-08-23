package outbox_test

import (
  "context"
  "database/sql"
  "errors"
  "github.com/VanceMichael/computeflow/internal/domain"
  "github.com/VanceMichael/computeflow/internal/outbox"
  "github.com/VanceMichael/computeflow/internal/testsupport"
  "github.com/google/uuid"
  "testing"
  "time"
)

func TestComputeFlowSenderMapsRemoteFailureToUnavailable(t *testing.T) {
  remote:=errors.New("remote failure");err:=outbox.Sender{Client:fakeDelivery{err:remote}}.Send(context.Background(),domain.OutboxMessage{EventKey:"e",Payload:"p",IdempotencyKey:"k"});if !errors.Is(err,domain.ErrUnavailable){t.Fatalf("got %v",err)};if errors.Is(err,remote){t.Fatal("remote error escaped")}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = testsupport.New
var _ = uuid.NewString
var _ = time.Second

type fakeDelivery struct{err error}
func(f fakeDelivery)Deliver(context.Context,string,string,string)error{return f.err}
