package capacity_test
import("github.com/VanceMichael/computeflow/internal/capacity";"testing";"time")
func TestComputeFlowBusinessWindowUsesRegionTimezone(t *testing.T){zone,_:=time.LoadLocation("Asia/Shanghai");from,to:=capacity.New(nil,zone).Window(time.Date(2026,8,23,23,0,0,0,time.UTC));if from.Location()!=zone||from.Hour()!=0||to.Sub(from)!=24*time.Hour{t.Fatalf("window=%v,%v",from,to)}}