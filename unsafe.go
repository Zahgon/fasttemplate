//go:build !appengine
// +build !appengine

package fasttemplate

func unsafeBytes2String(b []byte) string { _ = "STUB: not implemented"; return "" }

func unsafeString2Bytes(s string) (b []byte) { _ = "STUB: not implemented"; return nil }
