package main
import "testing"
func TestProcess(t *testing.T){r:=process(samples);if len(r)!=3||r[0].Department!="finance"||r[0].Priority!="high"||r[1].Department!="support"||r[2].Status!="pending_review"{t.Fatalf("unexpected results: %+v",r)}}
func TestEmpty(t *testing.T){if len(process(nil))!=0{t.Fatal("expected empty")}}
