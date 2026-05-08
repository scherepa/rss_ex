package main

import (
	"fmt"
	"log"
	"os"

	"net/http"

	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

func setupLogging() {
	// if no such file create
	out, err := os.OpenFile("app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	log.SetOutput(out)
}

func main() {
	fmt.Println("hello rss_ex")
	setupLogging()
	log.Println("--- rss_x log defined ----")
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT environment variable is not set")
	}

	router := chi.NewRouter()
	// cors here we have to define allowed domains
	// which is important for protection here open(not protected)
	// here all routs will use it
	//fmt.Printf("%#v\n", []string{"https:"+"//"+"*", "http:"+"//"+"*"})
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https:" + "//" + "*", "http:" + "//" + "*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, //how long to cache in seconds
		Debug:            os.Getenv("DEBUG") == "true",
	}))

	// but those do not prevent... and actually on postman we can add header about origin...
	//Typically we would define trusted proxies on .env and transform to []string
	// lets say front, some lodebalancer addition, and socket for example ::1

	/*var trustedProxies = []string{
	    "127.0.0.1/32",
	    "::1/128",
	    "10.0.0.0/8",
	}*/
	/*
	   func isTrustedProxy(ip string) bool {
	       parsed := net.ParseIP(ip)
	       if parsed == nil {
	           return false
	       }

	       for _, cidr := range trustedProxies {
	           _, subnet, err := net.ParseCIDR(cidr)
	           if err != nil {
	               continue
	           }

	           if subnet.Contains(parsed) {
	               return true
	           }
	       }

	       return false
	   }
	*/

	/*func realIP(r *http.Request) string {
	      remoteIP, _, err := net.SplitHostPort(r.RemoteAddr)
	      if err != nil {
	          return ""
	      }

	      // If sender is NOT trusted proxy,
	      // use direct remote addr only.
	      if !isTrustedProxy(remoteIP) {
	          return remoteIP
	      }

	      // Trusted proxy → inspect forwarded header
	      xff := r.Header.Get("X-Forwarded-For")

	      if xff == "" {
	          return remoteIP
	      }

	      parts := strings.Split(xff, ",")

	      // First IP is original client
	      clientIP := strings.TrimSpace(parts[0])

	      parsed := net.ParseIP(clientIP)
	      if parsed == nil {
	          return remoteIP
	      }

	      return clientIP
	  }
	*/

	// this one is not a good idea... maybe just load configs for dbs
	// and later on call it when ever you need

	for _, name := range ConnectionNames {
		db, err := InitConnection(name)
		if err != nil {
			// we want to stop here
			// why?
			// if one or more db connections not ready app should not bootstrap
			log.Fatalf("Connection %s not ready! Error: %#v", name, err)
		}
		defer db.Close()
		fmt.Printf("Connection '%s' is ready!\n", name)
		//config.PingConn(name)
		log.Printf("\u2705 Connection '%s' was \U0001F4CC added to map and is ready!\n", name)
	}
	log.Printf("Configuring Server on port: %s\n", port)
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}
	// actually to put routes here is a bad practice
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		fmt.Fprintln(w, "Hello from rss_ex")
	})
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})
	/*
		here we will define api routes...
		interesting how
			we will have to define middlewares, ratelimmiters, routes and handlers...
	*/
	v1Router := chi.NewRouter()
	// our rest api ready
	v1Router.Get("/healthz", handlerReadiness)
	v1Router.Get("/err", handlerErr)
	/*
		Mount attaches another http.Handler or chi Router as a subrouter along a routing path. It's very useful to split up a large API as many independent routers and compose them as a single service using Mount. See _examples/.

		Note that Mount() simply sets a wildcard along the `pattern` that will continue routing at the `handler`, which in most cases is another chi.Router. As a result, if you define two Mount() routes on the exact same pattern the mount will panic.
		pay attention

		my question why not Group?

		@param pattern string
		@param handler http.Handler
		@return *chi.Mux
	*/
	router.Mount("/v1", v1Router)
	log.Printf("Server starting on port: %+v\n", port)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	} else {
		log.Printf("Server ready on port: %+v!\n", port)
	}
	// never gets to this line why?
	log.Printf("Server listenning on port: %+v! Hello there\n", port)

	//log.Fatal(srv.ListenAndServe())
}
