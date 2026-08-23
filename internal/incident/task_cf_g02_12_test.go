package incident_test

import (
  "context"
  "errors"
  "github.com/VanceMichael/computeflow/internal/domain"
  "github.com/VanceMichael/computeflow/internal/incident"
  "github.com/VanceMichael/computeflow/internal/testsupport"
  "testing"
)

func TestComputeFlowIncidentTransitionRejectsStaleVersion(t *testing.T) {
  f:=testsupport.New(t);i,err:=incident.New(f.Store).Open(context.Background(),f.Port.ID,"","job","j","high","failure",f.Now);if err!=nil{t.Fatal(err)};i.Version=7;if err:=incident.New(f.Store).Transition(context.Background(),i,domain.IncidentAcknowledged);!errors.Is(err,domain.ErrConflict){t.Fatalf("got %v",err)}
}
