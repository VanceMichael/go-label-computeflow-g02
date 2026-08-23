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

func TestComputeFlowDeliveredOutboxCannotRetry(t *testing.T) {
  m:=domain.OutboxMessage{State:string(domain.OutboxDelivered),Attempts:1};if outbox.CanRetry(m,3){t.Fatal("delivered event retryable")}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = testsupport.New
var _ = uuid.NewString
var _ = time.Second
