package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func getLocalIP() (string, error) {
	// Use a dummy outbound connection to get the local IP
	conn, err := net.Dial("udp", "8.8.8.8:80") // doesn't actually send anything
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}
func main() {
	paths := os.Args[1:]
	if len(paths) < 1 {
		fmt.Println("no file paths in arguments, exiting")
		time.Sleep(4 * time.Second)
		return
	}

	first := paths[0]
	// fmt.Println("paths", paths)

	fpath := filepath.Clean(first)
	fname := filepath.Base(fpath)

	log.Printf("serve: %q\n -> %q", fpath, fname)

	http.HandleFunc("/gboi/", func(w http.ResponseWriter, r *http.Request) {

		h := w.Header()
		h.Set(
			"Content-Disposition",
			fmt.Sprintf(
				"attachment; filename=%q", fname,
			),
		)

		http.ServeFile(w, r, first)

		log.Println("done")

		time.Sleep(1 * time.Second)
		os.Exit(0)
	})
	port := 8080
	localIp, err := getLocalIP()
	if err != nil {
		panic(err)
	}
	localEndpointStr := fmt.Sprintf(
		"%s:%d", localIp, port,
	)
	localHttpStr := fmt.Sprintf(
		"http://%s/gboi/",
		localEndpointStr,
	)
	fmt.Println(localHttpStr)
	err = http.ListenAndServe("0.0.0.0:8080", nil)
	if err != nil {
		panic(err)
	}
}
