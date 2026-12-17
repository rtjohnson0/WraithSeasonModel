package main
// Prefer two days of overlap, but never move past the advanced file's own
// watermark. Missing data still receives the original seven-day seed.
func advancedRefreshStart(statsDate,advancedDate string)string{
 if advancedDate==""{return backDays(statsDate,7)}
 if advancedDate<statsDate{return backDays(advancedDate,2)}
 return backDays(statsDate,2)
}
