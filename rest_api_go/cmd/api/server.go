package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	mw "restapi/internal/api/middlewares"
	"restapi/internal/api/router"
	"restapi/repository/sqlconnect"

	_ "github.com/go-sql-driver/mysql"
)

// type user struct {
// 	Name string `json:"name"`
// 	Age  string `json:"age"`
// 	City string `json:"city"`
// }

// path/teachers/

func main() {

	_, err := sqlconnect.ConnectDB()
	if err != nil {
		fmt.Println("Error-----: ", err)
		return
	}

	port := ":3000"

	cert := "cert.pem"
	key := "key.pem"

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	// rl := mw.NewRateLimiter(5, time.Minute)

	// hppOptions := mw.HPPOptions{
	// 	CheckQuery:                  true,
	// 	CheckBody:                   true,
	// 	CheckBodyOnlyForContentType: "application/x-www-form-urlencoded",
	// 	Whitelist:                   []string{"sortBy", "sortOrder", "name", "age", "class"},
	// }

	// securedMux := mw.Cors(rl.Middleware(mw.ResponseTimeMiddleware(mw.SecurityHeaders(mw.Compression(mw.Hpp(hppOptions)(mux))))))

	// secureMux := utils.ApplyMiddlewares(mux, mw.Hpp(hppOptions), mw.Compression, mw.SecurityHeaders, mw.ResponseTimeMiddleware, rl.Middleware, mw.Cors)

	router := router.Router()
	secureMux := mw.SecurityHeaders(router)

	server := &http.Server{
		Addr: port,
		// Handler: mux,
		Handler: secureMux,
		// Handler:   middlewares.Cors(mux),
		TLSConfig: tlsConfig,
	}

	fmt.Println("Server is running on port", port)
	err = server.ListenAndServeTLS(cert, key)
	if err != nil {
		log.Fatalln("Error starting the server", err)
	}
}

// func main() {

// 	port := ":3000"

// 	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

// 		w.Write([]byte("Hello Root Route"))
// 		fmt.Println("Hello Root Route")
// 	})

// 	http.HandleFunc("/teachers", func(w http.ResponseWriter, r *http.Request) {

// 		fmt.Println(r.Method)
// 		switch r.Method {
// 		case http.MethodGet:

// 			// fmt.Println("Body: ", r.Body)
// 			// fmt.Println("Form: ", r.Form)
// 			// fmt.Println("Header: ", r.Header)
// 			// fmt.Println("Context: ", r.Context())
// 			// fmt.Println("ContextLength: ", r.ContentLength)
// 			// fmt.Println("Host: ", r.Host)
// 			// fmt.Println("Method: ", r.Method)
// 			// fmt.Println("Protocol: ", r.Proto)
// 			// fmt.Println("TLS: ", r.TLS)
// 			// fmt.Println("Trailer: ", r.Trailer)
// 			// fmt.Println("Transfer Encoding: ", r.TransferEncoding)
// 			// fmt.Println("URL: ", r.URL)
// 			// fmt.Println("User Agent: ", r.UserAgent())
// 			// fmt.Println("Port: ", r.URL.Port())
// 			// fmt.Println("URL Scheme: ", r.URL.Scheme)

// 			w.Write([]byte("Hello GET Method on Teachers Route"))
// 			fmt.Println("Hello GET Method on Teachers Route")
// 		case http.MethodPost:
// 			// Parse form data (necessary for x-www-form-urlencoded)
// 			// err := r.ParseForm()
// 			// if err != nil {
// 			// 	http.Error(w, "Error parsing form", http.StatusBadRequest)
// 			// 	return
// 			// }
// 			// fmt.Println("Form: ", r.Form)

// 			response := make(map[string]interface{})
// 			for key, value := range r.Form {
// 				response[key] = value[0]
// 			}

// 			fmt.Println("Response Map", response)

// 			//RAW Body
// 			body, err := io.ReadAll(r.Body)
// 			if err != nil {
// 				return
// 			}
// 			defer r.Body.Close()

// 			fmt.Println("RAW Body:", body)
// 			fmt.Println("RAW Body:", string(body))

// 			// if you expect json data, then unmarshal it
// 			var userInstance user
// 			err = json.Unmarshal(body, &userInstance)
// 			if err != nil {
// 				return
// 			}
// 			fmt.Println("Unmarshaled JSON into an instance of user struct", userInstance)
// 			fmt.Println("Receied user name as: ", userInstance.Name)

// 			//Prepare response data
// 			response1 := make(map[string]interface{})
// 			for key, value := range r.Form {
// 				response[key] = value[0]
// 			}
// 			err = json.Unmarshal(body, &response1)
// 			if err != nil {
// 				return
// 			}

// 			fmt.Println("Unmarshaled JSON into map", response1)
// 			// fmt.Println("Receied user name as: ", response1)

// 			fmt.Println("Body: ", r.Body)
// 			fmt.Println("Form: ", r.Form)
// 			fmt.Println("Header: ", r.Header)
// 			fmt.Println("Context: ", r.Context())
// 			fmt.Println("ContextLength: ", r.ContentLength)
// 			fmt.Println("Host: ", r.Host)
// 			fmt.Println("Method: ", r.Method)
// 			fmt.Println("Protocol: ", r.Proto)
// 			fmt.Println("TLS: ", r.TLS)
// 			fmt.Println("Trailer: ", r.Trailer)
// 			fmt.Println("Transfer Encoding: ", r.TransferEncoding)
// 			fmt.Println("URL: ", r.URL)
// 			fmt.Println("User Agent: ", r.UserAgent())
// 			fmt.Println("Port: ", r.URL.Port())
// 			fmt.Println("URL Scheme: ", r.URL.Scheme)

// 			w.Write([]byte("Hello POST Method on Teachers Route"))
// 			fmt.Println("Hello POST Method on Teachers Route")
// 		case http.MethodPut:
// 			w.Write([]byte("Hello PUT Method on Teachers Route"))
// 			fmt.Println("Hello PUT Method on Teachers Route")
// 		case http.MethodPatch:
// 			w.Write([]byte("Hello PATCH Method on Teachers Route"))
// 			fmt.Println("Hello PATCH Method on Teachers Route")
// 		case http.MethodDelete:
// 			w.Write([]byte("Hello DELETE Method on Teachers Route"))
// 			fmt.Println("Hello DELETE Method on Teachers Route")
// 		}

// 		w.Write([]byte("Hello Teachers Route"))
// 		fmt.Println("Hello Teachers Route")
// 	})

// 	http.HandleFunc("/students", func(w http.ResponseWriter, r *http.Request) {
// 		switch r.Method {
// 		case http.MethodGet:

// 			w.Write([]byte("Hello GET Method on Students Route"))
// 			fmt.Println("Hello GET Method on Students Route")
// 		case http.MethodPost:

// 			w.Write([]byte("Hello POST Method on Students Route"))
// 			fmt.Println("Hello POST Method on Students Route")
// 		case http.MethodPut:
// 			w.Write([]byte("Hello PUT Method on Students Route"))
// 			fmt.Println("Hello PUT Method on Students Route")
// 		case http.MethodPatch:
// 			w.Write([]byte("Hello PATCH Method on Students Route"))
// 			fmt.Println("Hello PATCH Method on Students Route")
// 		case http.MethodDelete:
// 			w.Write([]byte("Hello DELETE Method on Students Route"))
// 			fmt.Println("Hello DELETE Method on Students Route")
// 		}

// 		w.Write([]byte("Hello Students Route"))
// 		fmt.Println("Hello Students Route")
// 	})

// 	http.HandleFunc("/execs", func(w http.ResponseWriter, r *http.Request) {

// 		switch r.Method {
// 		case http.MethodGet:

// 			w.Write([]byte("Hello GET Method on Execs Route"))
// 			fmt.Println("Hello GET Method on Execs Route")
// 		case http.MethodPost:

// 			w.Write([]byte("Hello POST Method on Execs Route"))
// 			fmt.Println("Hello POST Method on Execs Route")
// 		case http.MethodPut:
// 			w.Write([]byte("Hello PUT Method on Execs Route"))
// 			fmt.Println("Hello PUT Method on Execs Route")
// 		case http.MethodPatch:
// 			w.Write([]byte("Hello PATCH Method on Execs Route"))
// 			fmt.Println("Hello PATCH Method on Execs Route")
// 		case http.MethodDelete:
// 			w.Write([]byte("Hello DELETE Method on Execs Route"))
// 			fmt.Println("Hello DELETE Method on Execs Route")
// 		}

// 		w.Write([]byte("Hello Execs Route"))
// 		fmt.Println("Hello Execs Route")
// 	})

// 	fmt.Println("Server is running on port", port)
// 	err := http.ListenAndServe(port, nil)
// 	if err != nil {
// 		log.Fatalln("Error starting the server", err)
// 	}
// }
