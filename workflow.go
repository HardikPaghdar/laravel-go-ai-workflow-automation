package main
import ("strings";"sync")
type Request struct { ID string; Text string }
type Result struct { ID string `json:"id"`; Department string `json:"department"`; Priority string `json:"priority"`; Status string `json:"status"` }
var samples=[]Request{{"REQ-101","urgent billing refund"},{"REQ-102","login error"},{"REQ-103","general inquiry"}}
func classify(r Request) Result {
 t:=strings.ToLower(r.Text)
 d,p:="general","normal"
 if strings.Contains(t,"billing") || strings.Contains(t,"refund"){d="finance"} else if strings.Contains(t,"login") || strings.Contains(t,"error"){d="support"}
 if strings.Contains(t,"urgent"){p="high"}
 return Result{r.ID,d,p,"pending_review"}
}
func process(in []Request) []Result {
 out:=make([]Result,len(in))
 var wg sync.WaitGroup
 jobs:=make(chan int)
 for w:=0;w<4;w++ {wg.Add(1);go func(){defer wg.Done();for i:=range jobs {out[i]=classify(in[i])}}()}
 for i:=range in {jobs<-i};close(jobs);wg.Wait();return out
}
