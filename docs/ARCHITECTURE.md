# Asset Engine Technical Architecture

This document provides a detailed technical overview of how the **Asset Engine** operates. It outlines the core components, their responsibilities, and the lifecycle of data as it moves through the system.

## System Overview Diagram

The following diagram illustrates the high-level architecture and how the different components interact when a user uploads or searches for an asset:

```mermaid
flowchart TD
    %% Define Client
    C[Client Application / User]
    
    subgraph API Layer [API & Routing Layer]
        Router[HTTP Router :8080]
        UH[Upload Handler<br/>POST /upload]
        SH[Search Handler<br/>GET /search]
        Router --> UH
        Router --> SH
    end
    
    subgraph Service Layer [Application Logic]
        Svc[Asset Service]
    end
    
    subgraph Infrastructure [Data & Storage]
        Redis[(Redis<br/>Rate Limiting)]
        R2[Cloudflare R2<br/>Blob Storage]
        ES[(Elasticsearch<br/>Metadata Search)]
        Prom[Prometheus<br/>Metrics Engine]
    end
    
    %% Connections for Upload Flow
    C -- "multipart/form-data" --> Router
    UH -- "Validate & Extract" --> Svc
    Svc -- "1. Check Rate Limit <br/> (max 5/min)" --> Redis
    Svc -- "2. Upload Binary" --> R2
    Svc -- "3. Index Metadata" --> ES
    Svc -. "Increment Counter" .-> Prom

    %% Connections for Search Flow
    C -- "?q=filename" --> Router
    SH -- "Query by filename" --> Svc
    Svc -- "Perform text search" --> ES
    ES -- "Return Asset Metadata" --> Svc
    Svc -- "JSON Response" --> SH
```

## Component Details

### 1. API & Routing Layer
- **Technology:** Go standard library `net/http`
- **Responsibility:** Receives incoming HTTP requests, handles multipart form data parsing, and routes requests to the appropriate service methods. Exposes endpoints like `/upload`, `/search`, `/metrics`, and `/swagger/`.

### 2. Service Layer (`AssetService`)
- **Technology:** Go
- **Responsibility:** Contains the core business logic. 
- **Upload Flow:**
  - Validates the incoming request and extracts the user ID and file metadata.
  - Queries **Redis** to check if the user has exceeded the rate limit (5 uploads per minute).
  - Generates a unique UUID for the asset.
  - Streams the file binary directly into **Cloudflare R2** via the AWS SDK for Go (v2).
  - Inserts a new document defining the asset's metadata (Filename, Type, Size, R2 URL, Timestamp) into **Elasticsearch**.
  - Emits telemetry data to **Prometheus** (e.g., total successful uploads).
- **Search Flow:**
  - Extracts the search query (filename).
  - Forwards the text search term directly to **Elasticsearch**.
  - Formats and returns the matching documents as a JSON array back to the client.

### 3. Data & Storage Components
- **Redis (Cache & Protection):** Acts as a fast, in-memory store exclusively used to track user request frequency and prevent API abuse via rate limiting.
- **Cloudflare R2 (Blob Storage):** Provides highly available, S3-compatible cloud storage. Stores the actual binary contents (images, videos, documents).
- **Elasticsearch (Search Engine):** Stores structural JSON documents of every uploaded file. Allows for highly-performant, scalable full-text searches over asset names and properties.

### 4. Observability & Discovery
- **Prometheus:** Periodically scrapes the `/metrics` endpoint to measure application vitals (like upload rates and rate-limit hits) for operational dashboards.
- **Swagger:** Auto-generated interactive API documentation available at `/swagger/index.html`.
