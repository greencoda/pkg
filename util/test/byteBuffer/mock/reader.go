package mock

import "github.com/stretchr/testify/mock"

type MockReader struct {
	mock.Mock
}

func (_m *MockReader) Read(p []byte) (n int, err error) {
	ret := _m.Called(p)

	var r0 int
	if rf, ok := ret.Get(0).(func([]byte) int); ok {
		r0 = rf(p)
	} else {
		r0 = ret.Get(0).(int)
	}

	var r1 error
	if rf, ok := ret.Get(1).(func([]byte) error); ok {
		r1 = rf(p)
	} else {
		r1 = ret.Get(1).(error)
	}

	return r0, r1
}
