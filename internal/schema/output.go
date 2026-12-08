// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package schema

// Output wraps transactions with optional metadata.
type Output struct {
	Metadata     *DocumentMetadata `json:"metadata,omitempty"`
	Transactions []*Transaction    `json:"transactions"`
}
