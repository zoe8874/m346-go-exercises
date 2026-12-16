package main 
import "net/http"

func handleHello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, HTTP!\n"))
}

func main() {
	http.HandleFunc("/", handleHello)
	http.ListenAndServe("127.0.0.1:8000", nil)
}

func fromCtoF(celsius)
{

	
}