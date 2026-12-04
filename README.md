# Go Load Balancer

## Features

- HTTP Reverse Proxy — forwards incoming HTTP requests to backend servers and returns their responses to clients.

- Round Robin — distributes requests sequentially across available backend servers.

- Health Checks — periodically checks backend availability through HTTP health endpoints.

- Backend Pool — stores backend servers and their health status.

- Automatic Recovery — restores unhealthy backends to the load balancing pool after a successful health check.

- Error Handling — returns 503 Service Unavailable when no healthy backends are available.

- Graceful Shutdown — handles SIGINT and SIGTERM signals and shuts down the application gracefully.

## Request Flow

The diagram below illustrates how the load balancer processes an incoming HTTP request.

1. Client sends an HTTP request to the load balancer.

2. Proxy receives the request and asks the Balancer to select a backend.

3. The load balancer polls the server pool to determine which servers are healthy.

4. Pool provides the current list of healthy backends.

5. The load balancer selects one of these servers using the Round Robin algorithm and passes its address to the proxy server.

6. Proxy forwards the original HTTP request to the selected backend.

7. Backend processes the request and sends an HTTP response back to the Proxy.

8. Proxy forwards the response to the Client.

![Request Flow](docs/images/uml-request-flow.png)