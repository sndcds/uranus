# Uranus

Uranus is an open-source platform for building and maintaining a high-quality, structured database of cultural organisations, venues, spaces and events.

Its purpose is to provide reliable, consistent and reusable information that cultural organisations can maintain as a single source of truth. This includes not only basic information about organisations and places, but also practical visitor information, accessibility details and event data. The Uranus API makes this information available to websites, applications and other services.
It provides a structured data model and a REST API for creating, managing and accessing this information.

## Components

- **Uranus API** – Go-based backend providing the application logic and REST API.
- **PostgreSQL / PostGIS** – Database for structured and geographic data.
- **Pluto** – Image server for managing images associated with events, venues, spaces and organizations.
- **Uranus Dashboard** – Vue-based web application for managing Uranus data.


## Start Service

```bash
go run uranus-api.go -config config.json
```

## Testing API Endpoints

API endpoints can be tested directly using `curl`.

Public endpoints can generally be accessed without authentication. Admin endpoints require a valid access token, which must be included in the `Authorization` header using the Bearer token format.

The HTTP method (GET, POST, PUT, DELETE, etc.), endpoint URL and required parameters depend on the individual endpoint.

**Example: Calling an admin endpoint**

```bash
curl -X GET http://localhost:9090/api/admin/user/choosable-orgs \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

**Example: Sending parameters as a JSON request body**

For endpoints that accept parameters in a JSON request body, use `-H "Content-Type: application/json"` and `-d` to provide the JSON data:

```bash
curl -X POST http://localhost:9090/api/events/filter \
  -H "Content-Type: application/json" \
  -d '{
    "search": "Flensburg",
    "limit": 10
  }'
```

The examples use an admin endpoint and a POST request, respectively. Replace the URLs, HTTP methods and parameters with those required by the endpoint you want to test. Public endpoints may not require the `Authorization` header.


## Example Application

[kulturbytes](https://kulturbytes.de) is an example of a frontend application built on the Uranus API. It provides an interface for browsing and discovering events, venues and cultural organizations.

It demonstrates how Uranus data can be used to build independent applications for browsing and presenting cultural information.

## Repositories

- [Uranus](https://github.com/sndcds/uranus) – API backend
- [Uranus Dashboard](https://github.com/sndcds/uranus-dashboard) – Management interface
- [Uranus Docs](https://github.com/sndcds/uranus-docs) – Documentation

## Documentation

The documentation is maintained in the [uranus-docs](https://github.com/sndcds/uranus-docs) repository.