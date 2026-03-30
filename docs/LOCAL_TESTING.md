# Local Testing Guide

This guide provides instructions on how to set up, run, and test the Asset Engine locally using Docker Compose, including configurations for Cloudflare R2, Prometheus, and Grafana.

## Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop) installed and running.
- [Go](https://golang.org/doc/install) (1.25+) installed.
- Cloudflare R2 account for asset storage.

## 1. Environment Configuration

The application requires credentials to connect to Cloudflare R2.
1. Copy the `.env.example` file to create a `.env` file in the project root:
   ```bash
   cp .env.example .env
   ```
2. Open your `.env` file and fill in your Cloudflare R2 details:
   ```env
   R2_ACCESS_KEY_ID=your_cloudflare_r2_access_key
   R2_SECRET_ACCESS_KEY=your_cloudflare_r2_secret_key
   R2_BUCKET_URL=https://<ACCOUNT_ID>.r2.cloudflarestorage.com/your-bucket-name
   ```

## 2. Start Infrastructure Services

The project uses Docker Compose to run local infrastructure dependencies (Elasticsearch, Redis, Prometheus, Grafana).

Run the following command in the project root to start all services in the background:
```bash
docker-compose up -d
```

### Available Services and Ports

| Service         | Local URL                    | Purpose / Details                                      |
| --------------- | ---------------------------- | ------------------------------------------------------ |
| **Elasticsearch**| `http://localhost:9200`      | Search engine for asset metadata.                      |
| **Redis**       | `localhost:6379`             | High-performance cache layer.                          |
| **Prometheus**  | `http://localhost:9090`      | Scrapes metrics from the Go app (on port 8080).        |
| **Grafana**     | `http://localhost:3000`      | Dashboards (Login: `admin` / Password: `admin`).       |

## 3. Run the Asset Engine Application

After the Docker services are running, you can start the Go backend on your local machine:

```bash
# Navigate to the project root and run the server
go run cmd/server/main.go
```
The application will start and listen on port `8080` by default.

## 4. Setting up Monitoring

1. Open **Grafana** at `http://localhost:3000`.
2. Login with username `admin` and password `admin` (You will be prompted to change it).
3. Add **Prometheus** as a Data Source:
   - Go to **Connections > Data Sources > Add data source**.
   - Select **Prometheus**.
   - For the Prometheus server URL, use `http://asset-prom:9090`.
   - Click **Save & Test**.

## 5. Shutting Down

To stop all running Docker containers and remove the networks, run:
```bash
docker-compose down
```
If you also want to delete the data volumes (e.g., Elasticsearch data), run:
```bash
docker-compose down -v
```
