package target

import (
	"errors"
	"fmt"
	"testing"
)

// Resolvers return these sentinels (sometimes wrapped with %w) so callers branch
// on errors.Is rather than matching message text. This pins that the wrapping is
// transparent and the sentinels stay distinct.
func TestSentinelErrors(t *testing.T) {
	t.Parallel()

	if errors.Is(ErrUnsupported, ErrSocketOwnerUnknown) {
		t.Error("ErrUnsupported and ErrSocketOwnerUnknown must be distinct")
	}

	// Mirrors how ResolveFile wraps ErrUnsupported with context.
	wrapped := fmt.Errorf("finding process by file is %w", ErrUnsupported)
	if !errors.Is(wrapped, ErrUnsupported) {
		t.Errorf("errors.Is should see ErrUnsupported through wrapping; got %q", wrapped)
	}
	if errors.Is(wrapped, ErrSocketOwnerUnknown) {
		t.Error("wrapped ErrUnsupported must not match ErrSocketOwnerUnknown")
	}
}

// A lookup that found nothing keeps its own message, which may quote the
// user's value, and is told apart by ErrNotFound alone.
func TestNotFound(t *testing.T) {
	t.Parallel()
	err := NotFound("file %s does not exist", "/tmp/permission denied")
	if err.Error() != "file /tmp/permission denied does not exist" {
		t.Errorf("message = %q", err)
	}
	if !errors.Is(err, ErrNotFound) || !errors.Is(fmt.Errorf("lookup: %w", err), ErrNotFound) {
		t.Error("errors.Is should match ErrNotFound, wrapped or not")
	}
	if errors.Is(err, ErrFileHolderHidden) || errors.Is(ErrFileHolderHidden, ErrNotFound) {
		t.Error("ErrNotFound must stay distinct from the other sentinels")
	}
}
