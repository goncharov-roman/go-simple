# Go Pet Project Plan for a Java Developer

You are a Java developer with no Go experience, so the best first projects are ones that map familiar backend concepts into Go's style: small binaries, explicit error handling, lightweight structure, and practical concurrency.

## Beginner-Friendly Ideas

### 1. CLI Todo App
Build a terminal app that can add, list, complete, and delete tasks.

What you'll learn:
- structs
- slices
- JSON file storage
- flags
- package layout

Java parallel:
- like a tiny service-layer app without a framework

### 2. URL Shortener In Memory
Create a small HTTP server with endpoints to shorten and resolve URLs.

What you'll learn:
- `net/http`
- handlers
- maps
- basic REST patterns

Variant:
- store links in a JSON file first, then PostgreSQL

### 3. Password Generator CLI
Generate passwords with flags like `--length`, `--digits`, `--symbols`.

What you'll learn:
- packages
- random generation
- CLI UX
- tests

Variant:
- add strength scoring and config file support

### 4. File Organizer
Scan a folder and move files by extension or date.

What you'll learn:
- filesystem APIs
- error handling
- reusable functions

Variant:
- dry-run mode and concurrent processing

## Good For Java Backend Developers

### 1. REST API For Notes Or Tasks
Build CRUD endpoints with PostgreSQL.

What you'll learn:
- routing
- DB access
- migrations
- request validation
- layered structure

Java parallel:
- controller/service/repository, but usually lighter in Go

Variants:
- plain `net/http`
- with `chi` router
- with JWT auth
- with Docker setup

### 2. Mini Job Scheduler
Accept jobs through an API and process them in the background.

What you'll learn:
- goroutines
- channels
- worker pools
- graceful shutdown

Java parallel:
- like a lightweight version of `@Async` plus queue workers

Variants:
- in-memory queue
- retry logic
- persistent queue with PostgreSQL
- scheduled jobs via cron

### 3. Log Aggregation Service
Receive logs over HTTP, then store and search them.

What you'll learn:
- streams
- batching
- concurrent consumers
- JSON handling

Variant:
- add filtering by level, service, and date

### 4. Config-Driven Service
Start an app from YAML or environment config and expose health/readiness endpoints.

What you'll learn:
- config loading
- app lifecycle
- observability basics

Java parallel:
- similar to Spring Boot config and actuator, but more manual and explicit

## Projects That Teach Real Go

### 1. Concurrent Web Scraper
Crawl a set of pages concurrently and collect titles or links.

What you'll learn:
- goroutines
- channels
- rate limiting
- cancellation with `context`

Variant:
- export results to CSV or SQLite

### 2. Worker Pool Image Processor
Resize or convert images using a worker pool.

What you'll learn:
- bounded concurrency
- job/result channels
- performance tuning

Variant:
- folder watcher that processes new files automatically

### 3. TCP Chat Server
Build a simple chat server over raw TCP.

What you'll learn:
- networking
- connections
- goroutines per client
- synchronization

Variant:
- private rooms
- nicknames
- basic protocol design

### 4. API Client SDK
Write a Go client for a public API such as GitHub, weather, or Stripe sandbox.

What you'll learn:
- HTTP clients
- interfaces
- retries
- pagination
- test doubles

Java parallel:
- similar to writing a typed REST client, but simpler and more direct

## More Product-Like Ideas

### 1. Expense Tracker
CLI or web API for income, expenses, and categories.

Variants:
- JSON storage
- PostgreSQL
- monthly reports
- CSV import/export

### 2. Habit Tracker
Track daily habits with streak calculations.

Variants:
- REST API
- Telegram bot
- web frontend later

### 3. Bookmark Manager
Save, search, and tag links.

Variants:
- full-text search
- duplicate detection
- import from browser exports

### 4. Dev Environment Dashboard
Show local service status, ports, Docker containers, and DB availability.

Best for:
- backend engineers who want a practical internal tool

## Fast Learning Approach

Pick one project and build it in 3 iterations:

### Version 1
- no database
- no framework
- standard library only

### Version 2
- add persistence
- add tests

### Version 3
- add concurrency
- add Docker
- add logging
- add graceful shutdown

This teaches Go better than starting with a large architecture.

## Best 5 Choices For You

1. REST API for tasks
2. Job queue or worker pool service
3. CLI todo app
4. Concurrent web scraper
5. API client SDK

## Recommended Starting Path

1. Start with `CLI todo app`
2. Then build `REST API for tasks`
3. Then build `job scheduler / worker pool`

This gives you:
- basic syntax and project structure
- HTTP and DB work
- concurrency, which is where Go starts to feel different from Java

## Strong First Project Recommendation

### Task API With Background Reminder Worker

Scope:
- CRUD tasks over HTTP
- store tasks in PostgreSQL
- background goroutine checks due reminders
- structured logging
- graceful shutdown
- Docker Compose for app and DB

Why this is good:
- familiar backend domain
- teaches HTTP, DB, and goroutines
- small enough to finish
- strong portfolio project
