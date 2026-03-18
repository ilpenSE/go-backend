package util

import (
  "fmt"
  "regexp"
  "strconv"
  "time"
)

func DurationToMs(duration string) time.Duration {
  re := regexp.MustCompile(`^(\d+)([smhd])$`)
  match := re.FindStringSubmatch(duration)
  
  if match == nil {
    return 7 * 24 * time.Hour // default 7 days
  }

  value, _ := strconv.Atoi(match[1])
  unit := match[2]

  switch unit {
  case "s": return time.Duration(value) * time.Second
  case "m": return time.Duration(value) * time.Minute
  case "h": return time.Duration(value) * time.Hour
  case "d": return time.Duration(value) * 24 * time.Hour
  default:  return 7 * 24 * time.Hour
  }
}
