package worker_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/matchbull6/go_chapterly/backend-go/internal/worker"
)

func TestEvery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		var runs atomic.Int32
		done := make(chan struct{})
		go func() {
			worker.Every(ctx, "test", time.Hour, func(context.Context) error {
				switch runs.Add(1) {
				case 1:
					panic("boom")
				case 2:
					return errors.New("failed")
				}
				return nil
			})
			close(done)
		}()

		synctest.Wait()
		assert.Equal(t, int32(1), runs.Load(), "runs immediately")

		time.Sleep(time.Hour)
		synctest.Wait()
		assert.Equal(t, int32(2), runs.Load(), "survives panic")

		time.Sleep(time.Hour)
		synctest.Wait()
		assert.Equal(t, int32(3), runs.Load(), "survives error")

		cancel()
		<-done
		assert.Equal(t, int32(3), runs.Load())
	})
}
