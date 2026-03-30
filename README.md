# Asset Engine

<p align="center">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker" />
  <img src="https://img.shields.io/badge/Cloudflare_R2-F38020?style=for-the-badge&logo=cloudflare&logoColor=white" alt="Cloudflare R2" />
  <img src="https://img.shields.io/badge/Redis-DC382D?style=for-the-badge&logo=redis&logoColor=white" alt="Redis" />
  <img src="https://img.shields.io/badge/Elasticsearch-005571?style=for-the-badge&logo=elasticsearch&logoColor=white" alt="Elasticsearch" />
  <img src="https://img.shields.io/badge/Prometheus-E6522C?style=for-the-badge&logo=prometheus&logoColor=white" alt="Prometheus" />
  <img src="https://img.shields.io/badge/Swagger-85EA2D?style=for-the-badge&logo=swagger&logoColor=black" alt="Swagger" />
</p>

Asset Engine is a high-performance backend service built in Go for managing, storing, and serving digital assets. 

## Overview

This project provides a robust API for handling assets, utilizing scalable storage solutions and caching mechanisms to ensure fast and reliable access to media content. 

### Key Features
- **Asset Storage & Retrieval:** Integrates with r2 cloudflare for scalable cloud object storage.
- **High-Performance Caching:** Utilizes Redis for caching frequently accessed data and optimizing API response times.
- **Search & Indexing:** Employs Elasticsearch to provide fast, full-text search capabilities across asset metadata.
- **Monitoring & Observability:** Configured with Prometheus to collect and expose detailed application metrics.
- **API Documentation:** Auto-generated interactive API documentation using Swagger (OpenAPI).

*For detailed technical diagrams and information on request flows, see the [Architecture Overview](./docs/ARCHITECTURE.md).*
*For instructions on how to set up the project locally (including Docker, Grafana, and R2), please refer to the [Local Testing Guide](./docs/LOCAL_TESTING.md).*

## Tech Stack
- **Language:** Go (1.25+)
- **Storage:** r2 cloudflare
- **Caching:** Redis
- **Search Engine:** Elasticsearch
- **Monitoring:** Prometheus
- **API Specs:** Swagger / swaggo
