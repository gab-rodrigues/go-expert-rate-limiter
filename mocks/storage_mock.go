package mocks

import (
	"context"
	"time"
)

type MockStorage struct {
	IncrementFunc func(ctx context.Context, key string, window time.Duration) (int64, error)
	CloseFunc     func() error
	callHistory   []MockCall
}

type MockCall struct {
	Method string
	Args   []interface{}
	Result []interface{}
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		callHistory: make([]MockCall, 0),
	}
}

func (m *MockStorage) Increment(ctx context.Context, key string, window time.Duration) (int64, error) {
	call := MockCall{
		Method: "Increment",
		Args:   []interface{}{ctx, key, window},
	}

	if m.IncrementFunc != nil {
		result, err := m.IncrementFunc(ctx, key, window)
		call.Result = []interface{}{result, err}
		m.callHistory = append(m.callHistory, call)
		return result, err
	}

	call.Result = []interface{}{int64(1), nil}
	m.callHistory = append(m.callHistory, call)
	return 1, nil
}

func (m *MockStorage) Close() error {
	call := MockCall{
		Method: "Close",
		Args:   []interface{}{},
	}

	if m.CloseFunc != nil {
		err := m.CloseFunc()
		call.Result = []interface{}{err}
		m.callHistory = append(m.callHistory, call)
		return err
	}

	call.Result = []interface{}{nil}
	m.callHistory = append(m.callHistory, call)
	return nil
}

func (m *MockStorage) GetCallHistory() []MockCall {
	return m.callHistory
}

func (m *MockStorage) Reset() {
	m.callHistory = make([]MockCall, 0)
}

func (m *MockStorage) AssertCalled(method string) bool {
	for _, call := range m.callHistory {
		if call.Method == method {
			return true
		}
	}
	return false
}

func (m *MockStorage) GetCallsForMethod(method string) []MockCall {
	var calls []MockCall
	for _, call := range m.callHistory {
		if call.Method == method {
			calls = append(calls, call)
		}
	}
	return calls
}
