package main_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

func valueFromCh(ctx context.Context, valueCh chan int) (*int, error) {
	select {
	case v := <-valueCh:
		return &v, nil
	case <-ctx.Done():
		return nil, errors.New("context was cancelled because of a timeout")
	}
}

func TestReadValueFromCh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		t.Attr("description", "Testing the valueFromCh function when the context is canceled after one minute, without waiting")
		ctx, cancelFn := context.WithTimeout(context.Background(), time.Minute)
		defer cancelFn()

		intCh := make(chan int)

		_, err := valueFromCh(ctx, intCh)
		if err == nil {
			t.Fatal("expected timeout error, got nil")
		}
	})

	synctest.Test(t, func(*testing.T) {
		timer := time.NewTimer(30 * time.Second)

		output := bytes.NewBuffer(nil)

		time.AfterFunc(10*time.Second, func() {
			fmt.Fprint(output, "Hello")
		})

		time.AfterFunc(20*time.Second, func() {
			fmt.Fprint(output, " World")
		})

		<-timer.C

		fmt.Printf("greet: %q\n", output.String())

		if str := output.String(); str != "Hello World" {
			t.Errorf("Expected 'Hello World', got %q", str)
		}
	})
}
