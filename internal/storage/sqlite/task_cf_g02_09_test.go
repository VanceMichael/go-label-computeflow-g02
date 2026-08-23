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

func TestComputeFlowCannotAssignClosedPool(t *testing.T) {
  f:=testsupport.New(t);l:=f.Lane(1);v:=f.Vehicle("closed");if _,err:=f.Store.DB.Exec("UPDATE lanes SET state='closed' WHERE id=?",l.ID);err!=nil{t.Fatal(err)};err:=f.Store.WithTx(context.Background(),func(ctx context.Context,tx *sql.Tx)error{ok,e:=f.Store.AssignLane(ctx,tx,uuid.NewString(),l.ID,v.ID,"worker",f.Now.Add(time.Minute));if e!=nil{return e};if ok{return errors.New("closed pool accepted")};return nil});if err!=nil{t.Fatal(err)}
}
var _ = sql.ErrNoRows
var _ = errors.Is
var _ = sqlite.Open
var _ = time.Second
