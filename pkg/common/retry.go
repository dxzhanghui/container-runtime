package common

import (
	"fmt"
	"log/slog"
	"time"
)

var RetryWaitTime = 7 * time.Second

// 2 + 3 + 4.5 + 6.75  = 16.25s
// retry 3 times with max 9.5s
func Retry(name string, job func() error) (err error) {
	waitTime := 2 * time.Second
	hasErr := false
	retryLoop := 0
	for waitTime < RetryWaitTime {
		if hasErr {
			slog.Warn(fmt.Sprintf("%s failed with error:%v, do %d retry after %v", name, err, retryLoop, waitTime))
			time.Sleep(waitTime)
			waitTime += waitTime / 2
		}
		err = job()
		if err == nil {
			if hasErr {
				slog.Info(fmt.Sprintf("retry %s successfully", name))
			}
			break
		}
		hasErr = true
		retryLoop += 1
		// slog.Warn(fmt.Sprintf("%s failed with error:%v, do %d retry after %v", name, err, retryLoop, waitTime))
		// time.Sleep(waitTime)
		// waitTime += waitTime / 2
	}

	return err
}
