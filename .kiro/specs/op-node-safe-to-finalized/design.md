# Design Document

## Overview

This design modifies the op-node's L1 block status handling to automatically trigger finalized block processing whenever a safe block is processed. The modification ensures that safe blocks are immediately treated as finalized blocks, effectively accelerating the finality process in the L2 chain without waiting for separate L1 finalized block signals.

The design focuses on two key components:
1. **Node-level handler modification** - Updating the `onL1Safe` callback in `node.go` to also trigger finalized processing
2. **Status tracker enhancement** - Modifying the `StatusTracker.OnL1Safe` method to also invoke finalized status updates

## Architecture

### Current Architecture

The current op-node architecture handles L1 block status through separate polling mechanisms:

```
L1 Source → Poll Safe Blocks → onL1Safe → StatusTracker.OnL1Safe
L1 Source → Poll Finalized Blocks → onL1Finalized → StatusTracker.OnL1Finalized
                                                  → Finalizer.OnL1Finalized
                                                  → SyncDeriver.OnL1Finalized
```

### Enhanced Architecture

The enhanced architecture maintains existing functionality while adding automatic finalized processing:

```
L1 Source → Poll Safe Blocks → onL1Safe → StatusTracker.OnL1Safe
                                       → StatusTracker.OnL1Finalized (NEW)
                                       → Finalizer.OnL1Finalized (NEW)
                                       → SyncDeriver.OnL1Finalized (NEW)

L1 Source → Poll Finalized Blocks → onL1Finalized → StatusTracker.OnL1Finalized
                                                  → Finalizer.OnL1Finalized
                                                  → SyncDeriver.OnL1Finalized
```

## Components and Interfaces

### 1. Node Handler Component (`op-node/node/node.go`)

**Location**: Lines 218-220 in the `initL1Handlers` method

**Current Implementation**:
```go
onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
    n.l2Driver.StatusTracker.OnL1Safe(sig)
}
```

**Enhanced Implementation**:
```go
onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
    n.l2Driver.StatusTracker.OnL1Safe(sig)
    // Also trigger finalized processing for the same block
    n.l2Driver.StatusTracker.OnL1Finalized(sig)
    n.l2Driver.Finalizer.OnL1Finalized(sig)
    n.l2Driver.SyncDeriver.OnL1Finalized(ctx)
}
```

### 2. Status Tracker Component (`op-node/rollup/status/status.go`)

**Location**: Lines 130-135 in the `OnL1Safe` method

**Current Implementation**:
```go
func (st *StatusTracker) OnL1Safe(x eth.L1BlockRef) {
    st.log.Info("New L1 safe block", "l1_safe", x)
    st.metrics.RecordL1Ref("l1_safe", x)
    st.data.SafeL1 = x
    st.UpdateSyncStatus()
}
```

**Enhanced Implementation**:
```go
func (st *StatusTracker) OnL1Safe(x eth.L1BlockRef) {
    st.log.Info("New L1 safe block", "l1_safe", x)
    st.metrics.RecordL1Ref("l1_safe", x)
    st.data.SafeL1 = x
    st.UpdateSyncStatus()

    // Also process as finalized block
    st.OnL1Finalized(x)
}
```

### 3. Interface Compatibility

The design maintains full compatibility with existing interfaces:

- `SyncStatusTracker` interface remains unchanged
- `Finalizer` interface remains unchanged
- `SyncDeriver` interface remains unchanged
- All existing method signatures are preserved

## Data Models

### SyncStatus Data Structure

The `eth.SyncStatus` structure already contains both safe and finalized fields:

```go
type SyncStatus struct {
    SafeL1      L1BlockRef
    FinalizedL1 L1BlockRef
    CurrentL1Finalized L1BlockRef
    // ... other fields
}
```

The enhanced implementation will update both safe and finalized fields when processing safe blocks.

### Finality Data Tracking

The `Finalizer` component maintains internal finality data structures that track L1-L2 block relationships. The enhanced design ensures these structures are updated when safe blocks are processed as finalized.

## Error Handling

### Duplicate Processing Protection

The design handles potential duplicate finalized processing gracefully:

1. **StatusTracker Level**: The `OnL1Finalized` method checks if the finalized block number is newer before updating
2. **Finalizer Level**: The finalizer's `OnL1Finalized` method includes built-in protection against older finalization signals
3. **Metrics Level**: Duplicate metric recording is handled by the underlying metrics system

### Existing Error Handling Preservation

All existing error handling mechanisms remain intact:
- L1 temporary errors continue to be handled by the finalizer
- Reset events continue to clear finality data appropriately
- L1 chain validation continues to function normally

## Testing Strategy

### Unit Tests

1. **Node Handler Tests**
   - Test that `onL1Safe` calls both safe and finalized processing
   - Verify correct context and block reference passing
   - Test error propagation from finalized processing

2. **Status Tracker Tests**
   - Test that `OnL1Safe` updates both safe and finalized status
   - Verify proper logging for both safe and finalized events
   - Test metrics recording for both status types

3. **Integration Tests**
   - Test end-to-end safe-to-finalized processing
   - Verify duplicate finalized signal handling
   - Test interaction with existing finalized polling

### Regression Tests

1. **Existing Functionality Tests**
   - Verify existing L1 finalized polling continues to work
   - Test that explicit finalized signals are processed normally
   - Ensure no breaking changes to existing APIs

2. **Performance Tests**
   - Measure impact of additional finalized processing
   - Verify no significant performance degradation
   - Test memory usage with enhanced processing

### Edge Case Tests

1. **Duplicate Signal Handling**
   - Test processing when both safe and explicit finalized signals arrive for same block
   - Verify graceful handling of out-of-order signals
   - Test behavior with rapid successive safe block signals

2. **Error Scenarios**
   - Test behavior when finalized processing fails during safe processing
   - Verify system recovery from finalized processing errors
   - Test handling of invalid block references

## Implementation Considerations

### Thread Safety

Both components (`StatusTracker` and `Finalizer`) use mutex locks to ensure thread safety. The enhanced design maintains this safety by:
- Calling existing thread-safe methods
- Not introducing new shared state
- Preserving existing locking patterns

### Performance Impact

The design minimizes performance impact by:
- Reusing existing code paths for finalized processing
- Not duplicating data structures or computations
- Leveraging existing duplicate protection mechanisms

### Backward Compatibility

The design ensures full backward compatibility by:
- Not modifying any existing interfaces
- Preserving all existing method signatures
- Maintaining existing logging and metrics formats
- Not changing any external APIs or behaviors
