// Package netutil provides free port discovery, local IP, node info, and URL parsing.
//
//	l, port, err := netutil.ReservePort("localhost")
//	if err != nil {
//		return err
//	}
//	go server.Serve(l)
package netutil
