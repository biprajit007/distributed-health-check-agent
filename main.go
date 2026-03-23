package main
import (
  "encoding/json"; "net/http"; "os"; "time"
)
type Status struct { Hostname string `json:"hostname"`; Time string `json:"time"`; Ok bool `json:"ok"` }
func main(){ host,_:=os.Hostname(); http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){ json.NewEncoder(w).Encode(Status{Hostname:host, Time:time.Now().Format(time.RFC3339), Ok:true}) }); http.ListenAndServe(":8081", nil) }
