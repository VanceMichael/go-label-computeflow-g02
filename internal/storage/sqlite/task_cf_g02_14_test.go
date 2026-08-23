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

func TestComputeFlowIncidentPageTotalMatchesActiveRows(t *testing.T) {
  f:=testsupport.New(t);for _,st:=range []domain.IncidentState{domain.IncidentOpen,domain.IncidentAcknowledged,domain.IncidentClosed}{if err:=f.Store.InsertIncident(context.Background(),domain.Incident{ID:uuid.NewString(),PortID:f.Port.ID,State:st,Severity:"high",Description:"x",Version:1,CreatedAt:f.Now});err!=nil{t.Fatal(err)}};items,total,err:=f.Store.ListOpenIncidents(context.Background(),f.Port.ID,20,0);if err!=nil{t.Fatal(err)};if total!=2||len(items)!=2{t.Fatalf("total=%d rows=%d",total,len(items))}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
