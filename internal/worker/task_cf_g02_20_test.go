package worker_test
import("github.com/VanceMichael/computeflow/internal/domain";"github.com/VanceMichael/computeflow/internal/worker";"testing";"time")
func TestComputeFlowCompletedRunIsNeverRetryable(t *testing.T){r:=worker.NewRecoveryState();if err:=r.Begin("run",time.Now());err!=nil{t.Fatal(err)};r.Mark("run",domain.RunCompleted);if r.Retryable("run",3){t.Fatal("completed run was retryable")}}