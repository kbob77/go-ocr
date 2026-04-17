package ocr

// Option configures a Client.
type Option func(*Client)

// WithMinCharSize sets the minimum pixel dimensions a detected region must meet
// to be treated as a character. Smaller regions are discarded as noise.
// Defaults: width=3, height=5.
func WithMinCharSize(width, height int) Option {
	return func(c *Client) {
		c.minCharW = width
		c.minCharH = height
	}
}
