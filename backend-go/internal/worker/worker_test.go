package worker_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/matchbull6/go_chapterly/backend-go/internal/worker"
)

func TestEvery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		runs := 0
		done := make(chan struct{})
		go func() {
			worker.Every(ctx, "test", time.Hour, func(context.Context) error {
				runs++
				switch runs {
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
		assert.Equal(t, 1, runs, "runs immediately")

		time.Sleep(time.Hour)
		synctest.Wait()
		assert.Equal(t, 2, runs, "survives panic")

		time.Sleep(time.Hour)
		synctest.Wait()
		assert.Equal(t, 3, runs, "survives error")

		cancel()
		<-done
		assert.Equal(t, 3, runs)
	})
}
