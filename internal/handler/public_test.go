package handler

import "testing"

func TestTrustedImageProxyURL(t *testing.T) {
	trusted := []string{
		"https://1drv.ms/u/example",
		"https://public.bn.files.1drv.com/y4m",
		"https://my.microsoftpersonalcontent.com/personal/example/_layouts/15/download.aspx",
		"https://foo.microsoftpersonalcontent.com/personal/example/_layouts/15/download.aspx",
		"https://tenant.sharepoint.com/path/image.png",
		"https://onedrive.live.com/download?resid=abc",
	}
	for _, rawURL := range trusted {
		if !isTrustedImageProxyURL(rawURL) {
			t.Fatalf("expected trusted URL: %s", rawURL)
		}
	}
}

func TestUntrustedImageProxyURL(t *testing.T) {
	untrusted := []string{
		"http://1drv.ms/u/example",
		"https://evil1drv.com/image.png",
		"https://microsoftpersonalcontent.com.evil.test/image.png",
		"https://sharepoint.com.evil.test/image.png",
		"https://127.0.0.1/image.png",
		"not a url",
	}
	for _, rawURL := range untrusted {
		if isTrustedImageProxyURL(rawURL) {
			t.Fatalf("expected untrusted URL: %s", rawURL)
		}
	}
}
