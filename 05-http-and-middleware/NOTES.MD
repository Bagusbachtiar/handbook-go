http And Middleware

1. Core net/http Building Blocks

• http.NewServeMux() (Request Multiplexer / Router): Matches incoming HTTP methods and URL paths (e.g., "GET /health", "GET /dashboard") and dispatches them to the right handler.
• http.Handler Interface: Any type that implements ServeHTTP(w http.ResponseWriter, r *http.Request). Both ServeMux and individual handlers satisfy this interface.
• http.HandlerFunc(fn) Adapter: A built-in Go type adapter that converts a plain function func(w http.ResponseWriter, r *http.Request) into an http.Handler object automatically so it can be wrapped by middleware.

2. How Go Middleware Works (The Onion / Wrapper Pattern)

• Standard Signature:go
func myMiddleware(next http.Handler) http.Handler
Use code with caution.
• Execution Lifecycle (next.ServeHTTP(w, r)):
	1. Before next.ServeHTTP(w, r): Runs incoming checks (e.g., starting a latency timer, validating X-API-Key or JWT headers). If validation fails, write an error (http.Error(..., 401)) and return early to block the request.
	2. Calling next.ServeHTTP(w, r): Hands control forward to the next middleware or final route handler (identical to return $next($request); in Laravel).
	3. After next.ServeHTTP(w, r): Runs post-processing logic on the way out (e.g., logging total response duration via time.Since(start)).

3. Route-Level vs. Global Middleware

• Route-Level Middleware: Wraps a single endpoint so only that route requires authentication:go
protected := apiKeyMiddleware(http.HandlerFunc(secretDashboardHandler))
mux.Handle("GET /dashboard", protected)
Use code with caution.
• Global Middleware: Wraps the entire mux router so every incoming HTTP request passes through it:go
serverWithLogs := loggingMiddleware(mux)
http.ListenAndServe(":8080", serverWithLogs)
Use code with caution.