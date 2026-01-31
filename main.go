package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

// Try not to use extensions heavily


type Server interface {
	Address() 			string
	IsAlive() 			bool
	Serve(rw http.ResponseWriter, req *http.Request)
}

type simpleServer struct {
	addr 				string
	proxy 				*httputil.ReverseProxy
}

type LoadBalancer struct {
	port 				string
	roundRobinCount int
	servers []Server
}

func newLoadBalancer(port string, servers []Server) *LoadBalancer {
	
	return &LoadBalancer{
		port: port,
		servers: servers,
	}
}

func newSimpleServer(addr string) *simpleServer {
	url, err := url.Parse(addr)
	handleError(err)
	return &simpleServer{ // Return a new instance of a server
		addr: addr,
		proxy: httputil.NewSingleHostReverseProxy(url),
	}	
}

func handleError(err error) {
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

// s is the simple server, which provides a proxy which allows us to forward requests where we serve the same link to different backend servers
func (s *simpleServer) Address() string {return s.addr}
func (s *simpleServer) IsAlive() bool {return true}
func (s *simpleServer) Serve(rw http.ResponseWriter, req *http.Request) {
	s.proxy.ServeHTTP(rw, req)
}

// 2 Methods for lb
func (lb *LoadBalancer) getNextAvailableServer() Server {
	server := lb.servers[lb.roundRobinCount%len(lb.servers)]
	if !server.IsAlive() {
		lb.roundRobinCount++
		server = lb.servers[lb.roundRobinCount%len(lb.servers)]
	}
	lb.roundRobinCount++
	return server
	
}

func (lb *LoadBalancer) serveProxy(rw http.ResponseWriter, req *http.Request) {
	targetServer := lb.getNextAvailableServer()
	fmt.Printf("Forwarding request to %s\n", targetServer.Address())
	targetServer.Serve(rw, req)
}

func main() {
	servers := []Server{
		newSimpleServer("http://localhost:8081"),
		newSimpleServer("http://localhost:8082"),
		newSimpleServer("http://localhost:8083"),
	}

	lb := newLoadBalancer(":8080", servers)
	handleRedirect := func(rw http.ResponseWriter, req *http.Request) {
		lb.serveProxy(rw, req)
	}
	http.HandleFunc("/", handleRedirect)
	
	fmt.Printf("Requets being served on port %s\n", lb.port)
	http.ListenAndServe(":"+lb.port, nil)
}



