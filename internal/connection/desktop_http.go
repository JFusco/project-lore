package connection

import "net/http"

// The desktop operator has no account. Refuse decorated requests before
// parsing the body, including account headers on a later tool return.
// A fresh private listener belongs to one run. A bad route spoils it.
func localDesktopRequest(r *http.Request, localAddr string) bool {
	if r.Host != localAddr || r.URL.User != nil || r.RequestURI != r.URL.Path || len(r.Trailer) > 0 || len(r.TransferEncoding) > 0 {
		return false
	}
	for key := range r.Header {
		switch key {
		case "Content-Length", "Content-Type", "User-Agent", "Accept", "Accept-Encoding", "Connection":
		default:
			return false
		}
	}
	return true
}
