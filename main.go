package main

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

//go:embed templates/*.html
var templateFS embed.FS

type PageData struct {
	Input  string
	Result string
	Error  string
}

func main() {
	host := os.Getenv("HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/swap", swapHandler)

	addr := host + ":" + port
	fmt.Printf("Server starting on %s...\n", addr)
	if host == "0.0.0.0" {
		fmt.Printf("Access at http://localhost:%s\n", port)
	} else {
		fmt.Printf("Access at http://%s:%s\n", host, port)
	}

	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
		os.Exit(1)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFS(templateFS, "templates/index.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error loading template: %v", err), http.StatusInternalServerError)
		return
	}

	data := PageData{
		Input: "",
	}

	if err := tmpl.Execute(w, data); err != nil {
		fmt.Printf("Error executing template: %v\n", err)
	}
}

func swapHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	input := r.FormValue("url")
	if input == "" {
		renderError(w, "Vänligen ange en URL", "")
		return
	}

	input = strings.TrimSpace(input)

	result, err := swapURL(input)
	if err != nil {
		renderError(w, err.Error(), input)
		return
	}

	tmpl, err := template.ParseFS(templateFS, "templates/index.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error loading template: %v", err), http.StatusInternalServerError)
		return
	}

	data := PageData{
		Input:  input,
		Result: result,
		Error:  "",
	}

	if err := tmpl.Execute(w, data); err != nil {
		fmt.Printf("Error executing template: %v\n", err)
	}
}

func swapURL(input string) (string, error) {
	if !strings.HasPrefix(input, "https://") && !strings.HasPrefix(input, "http://") {
		return "", fmt.Errorf("URL måste börja med http:// eller https://")
	}

	if !strings.Contains(input, ".sharepoint.com") {
		return "", fmt.Errorf("URL:en verkar inte vara en SharePoint-länk")
	}

	if !strings.Contains(input, "_solkompaniet_se") {
		return "", fmt.Errorf("URL:en innehåller inte '_solkompaniet_se' - inget att byta")
	}

	result := strings.ReplaceAll(input, "_solkompaniet_se", "_alstraenergy_se")

	return result, nil
}

func renderError(w http.ResponseWriter, errMsg string, input string) {
	tmpl, err := template.ParseFS(templateFS, "templates/index.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error loading template: %v", err), http.StatusInternalServerError)
		return
	}

	data := PageData{
		Input:  input,
		Result: "",
		Error:  errMsg,
	}

	if err := tmpl.Execute(w, data); err != nil {
		fmt.Printf("Error executing template: %v\n", err)
	}
}
