package main

import ("encoding/json"; "strings")

// Only explicit, game-specific player status carried by a current live box
// is eligible. Missing status, inactivity, or low minutes is not proof of an
// injury or ejection. Avoid presenting live recommendations for known exits.
func explicitLiveAvailability(raw string) string {
 switch strings.ToLower(strings.TrimSpace(raw)){
 case "out","ruled out","will not return","out for game":return "OUT"
 case "ejected":return "EJECTED"
 default:return ""
 }
}
func liveUnavailable(status string)bool{return status=="OUT"||status=="EJECTED"}

func decodeLiveAvailability(raw json.RawMessage) string {
 var status string
 if json.Unmarshal(raw,&status)!=nil{return ""}
 return explicitLiveAvailability(status)
}
