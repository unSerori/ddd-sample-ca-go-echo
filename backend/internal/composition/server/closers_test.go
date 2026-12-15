package server

import (
	"errors"
	"slices"
	"testing"
)

// 破棄処理の登録と実行、逆順で実行されるか。
func TestClosersCloseAll(t *testing.T) {
	t.Parallel()

	var got []int
	cls := &closers{}
	for i := range 3 {
		cls.add(func() error {
			got = append(got, i)
			return nil
		})
	}

	if err := cls.closeAll(); err != nil {
		t.Errorf("closeAll() = %v, want nil", err)
	}

	if want := []int{2, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("closeAll() call order = %v, want %v", got, want)
	}
}

// 失敗しても残りを実行し、すべてのエラーを返す
func TestClosersCloseAllError(t *testing.T) {
	t.Parallel()

	errFirst := errors.New("first")
	errSecond := errors.New("second")

	called := false
	cls := &closers{}
	cls.add(func() error { return errFirst })
	cls.add(func() error {
		called = true
		return nil
	})
	cls.add(func() error { return errSecond })
	err := cls.closeAll()

	if !called {
		t.Errorf("closeAll() dit not call the next closer after an error, want it called")
	}

	if !errors.Is(err, errFirst) || !errors.Is(err, errSecond) {
		t.Errorf("err = %v, want both errors", err)
	}
}

// エラーを作らない場合はnil
func TestClosersCloseAllEmpty(t *testing.T) {
	t.Parallel()

	cls := &closers{}
	if err := cls.closeAll(); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}
