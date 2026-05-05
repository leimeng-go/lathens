package config

import "time"

// TimeoutConf is a common struct for anything with a timeout.
// TimeoutConf 是任何带有超时的功能的通用结构体。
type TimeoutConf struct {
	Timeout int `validate:"required"`
}

// TimeoutDuration returns the timeout as time.duration.
// TimeoutDuration 将超时返回为 time.Duration。
func (t *TimeoutConf) TimeoutDuration() time.Duration {
	return GetTimeoutDuration(t.Timeout)
}

// GetTimeoutDuration returns the timeout as time.duration.
// GetTimeoutDuration 将超时返回为 time.Duration。
func GetTimeoutDuration(timeout int) time.Duration {
	return time.Second * time.Duration(timeout)
}
