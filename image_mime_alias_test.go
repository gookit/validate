package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// both jpg and jpeg map to image/jpeg. the lookup used to stop at the first matching
// map entry, so depending on the map iteration order one of the two aliases was
// rejected even though it was allowed.
func TestIsImageMimeTypes_jpegAliases(t *testing.T) {
	v := &Validation{}

	// run it a few times: map iteration order changes between runs
	for i := 0; i < 64; i++ {
		assert.True(t, v.isImageMimeTypes("image/jpeg", "jpg"))
		assert.True(t, v.isImageMimeTypes("image/jpeg", "jpeg"))
		assert.True(t, v.isImageMimeTypes("image/jpeg", "jpg", "jpeg"))
		// no extension limit: any image mime is fine
		assert.True(t, v.isImageMimeTypes("image/jpeg"))
	}

	// a mime that does not match the allowed extension is still rejected
	assert.False(t, v.isImageMimeTypes("image/jpeg", "png"))
	assert.False(t, v.isImageMimeTypes("image/png", "jpg"))
	// not an image
	assert.False(t, v.isImageMimeTypes("text/plain", "jpg"))
	assert.False(t, v.isImageMimeTypes("text/plain"))
	// empty mime
	assert.False(t, v.isImageMimeTypes("", "jpg"))
	// an empty extension argument must not match an image
	assert.False(t, v.isImageMimeTypes("image/jpeg", ""))
}
