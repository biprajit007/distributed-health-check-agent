# Distributed Health Check Agent

Tiny HTTP health agent for deployment on multiple nodes.

## Features
- `/health` endpoint
- Hostname and timestamp payload
- Minimal deployment footprint

## Usage
```bash
go run .
curl http://localhost:8081/health
```
