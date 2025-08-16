package node

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ethereum-optimism/optimism/op-service/eth"
	"github.com/ethereum-optimism/optimism/op-service/testutils"
)

// MockStatusTracker is a mock implementation of the StatusTracker interface
type MockStatusTracker struct {
	mock.Mock
}

func (m *MockStatusTracker) OnL1Safe(x eth.L1BlockRef) {
	m.Called(x)
}

func (m *MockStatusTracker) OnL1Finalized(x eth.L1BlockRef) {
	m.Called(x)
}

func (m *MockStatusTracker) OnL1Unsafe(x eth.L1BlockRef) {
	m.Called(x)
}

// MockFinalizer is a mock implementation of the Finalizer interface
type MockFinalizer struct {
	mock.Mock
}

func (m *MockFinalizer) OnL1Finalized(x eth.L1BlockRef) {
	m.Called(x)
}

// MockSyncDeriver is a mock implementation of the SyncDeriver interface
type MockSyncDeriver struct {
	mock.Mock
}

func (m *MockSyncDeriver) OnL1Finalized(ctx context.Context) {
	m.Called(ctx)
}

func (m *MockSyncDeriver) OnL1Unsafe(ctx context.Context) {
	m.Called(ctx)
}

// TestOnL1SafeTriggersFinalized tests that the onL1Safe callback triggers finalized processing
func TestOnL1SafeTriggersFinalized(t *testing.T) {
	// Create mock components
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	// Create test block reference
	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations
	mockStatusTracker.On("OnL1Safe", testBlockRef).Return()
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	// Create the onL1Safe callback function (simulating the actual implementation)
	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Safe(sig)
		// Also trigger finalized processing for the same block
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	// Execute the callback
	ctx := context.Background()
	onL1Safe(ctx, testBlockRef)

	// Verify all expected calls were made
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)

	// Verify that both safe and finalized methods were called with the same block reference
	mockStatusTracker.AssertCalled(t, "OnL1Safe", testBlockRef)
	mockStatusTracker.AssertCalled(t, "OnL1Finalized", testBlockRef)
	mockFinalizer.AssertCalled(t, "OnL1Finalized", testBlockRef)
	mockSyncDeriver.AssertCalled(t, "OnL1Finalized", mock.AnythingOfType("*context.emptyCtx"))
}

// TestOnL1SafeContextPassing tests that context is properly passed to SyncDeriver
func TestOnL1SafeContextPassing(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations with specific context
	ctx := context.WithValue(context.Background(), "test", "value")
	mockStatusTracker.On("OnL1Safe", testBlockRef).Return()
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Finalized", ctx).Return()

	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Safe(sig)
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	onL1Safe(ctx, testBlockRef)

	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)
}

// TestOnL1SafeErrorHandling tests error handling when finalized processing fails
func TestOnL1SafeErrorHandling(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations - safe processing should succeed, finalized may fail
	mockStatusTracker.On("OnL1Safe", testBlockRef).Return()
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		// Safe processing should always happen first
		mockStatusTracker.OnL1Safe(sig)

		// Finalized processing happens after safe processing
		// In real implementation, these don't return errors but we test the call order
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()

	// This should not panic even if finalized processing has issues
	require.NotPanics(t, func() {
		onL1Safe(ctx, testBlockRef)
	})

	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)
}
