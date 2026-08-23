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

func TestComputeFlowLeaseRecoveryKeepsLiveLease(t *testing.T) {
  f:=testsupport.New(t); l:=f.Lane(1); v:=f.Vehicle("live"); f.Tx(func(ctx context.Context,tx *sql.Tx){if err:=f.Store.AssignLane(ctx,tx,uuid.NewString(),l.ID,v.ID,"worker",f.Now.Add(time.Hour));err!=nil{t.Fatal(err)}})
  n,err:=f.Store.ExpireLeases(context.Background(),f.Now);if err!=nil{t.Fatal(err)};if n!=0{t.Fatalf("released live leases=%d",n)};var state string;if err:=f.Store.DB.QueryRow("SELECT state FROM lane_assignments WHERE lane_id=?",l.ID).Scan(&state);err!=nil{t.Fatal(err)};if state!="active"{t.Fatalf("state=%s",state)}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
