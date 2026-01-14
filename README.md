# Token Bucket Algorithm in Go

A robust, thread-safe implementation of the **Token Bucket Algorithm** for rate limiting, written in Go. This project demonstrates how to control traffic flow using the "Lazy Refill" strategy, making it efficient and suitable for high-performance applications.

## 🚀 Features

- **Efficient Lazy Refill**: Tokens are calculated and refilled only when a request arrives, avoiding expensive background tickers.
- **Thread-Safe**: Uses `sync.Mutex` to ensure safe concurrent access in multi-threaded environments (e.g., HTTP servers).
- **Simple API**: Easy-to-use `NewBucket` and `Allow()` methods.

## 📂 Project Structure

- **`bucket.go`**: The core library containing the `Bucket` struct and the logic for `Allow()`.
- **`cmd/cli/`**: A simple command-line simulation to visualize bursts and refills.
- **`cmd/server/`**: A real-world example using the rate limiter as HTTP middleware.

## 🛠️ How to Run

### 1. Run the CLI Simulation
See the algorithm in action with a text-based burndown test.

```bash
go run cmd/cli/main.go
```

**What you'll see:** 
- A burst of 10 requests (5 allowed, 5 denied).
- Use of `time.Sleep` to demonstrate the bucket refilling over time.

### 2. Run the HTTP API Server
Test the rate limiter against a real web server.

1. **Start the Server**:
   ```bash
   go run cmd/server/main.go
   ```
   The server runs on `http://localhost:8080`.

2. **Test with curl**:
   Open a new terminal and run this loop to fire 10 requests rapidly:
   ```bash
   for i in {1..10}; do curl -i http://localhost:8080/; echo; done
   ```
   
   **Expected Behavior**:
   - The first 5 requests return **200 OK**.
   - Subsequent requests return **429 Too Many Requests**.

## 🧠 How It Works

The **Token Bucket** algorithm is like a bucket being filled with water (tokens) at a constant rate.
1. **Capacity**: The bucket has a maximum size (e.g., 5 tokens).
2. **Refill**: Tokens are added at a fixed rate (e.g., 1 token/sec).
3. **Usage**: Every request must "pay" 1 token to proceed.
   - If the bucket has tokens: Request allowed, token removed.
   - If the bucket is empty: Request denied.

This allows for **bursts** of traffic (up to capacity) while enforcing a long-term **average rate**.
