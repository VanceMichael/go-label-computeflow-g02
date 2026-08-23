package incident_test

import (
  "context"
  "errors"
  "github.com/VanceMichael/computeflow/internal/domain"
  "github.com/VanceMichael/computeflow/internal/incident"
  "github.com/VanceMichael/computeflow/internal/testsupport"
  "testing"
)

func TestComputeFlowEvidenceWriterClosesAfterWriteFailure(t *testing.T) {
  closed:=0;arch:=incident.Archiver{Open:func(context.Context,string)(incident.EvidenceWriter,error){return &failingWriter{closed:&closed},nil}};if err:=arch.ArchiveEvidence(context.Background(),[]string{"evidence"},[]byte("x"));err==nil{t.Fatal("write unexpectedly succeeded")};if closed!=1{t.Fatalf("closed=%d",closed)}
}

type failingWriter struct{closed *int}
func(w *failingWriter)Write([]byte)(int,error){return 0,errors.New("disk full")}
func(w *failingWriter)Close()error{*w.closed++;return nil}
