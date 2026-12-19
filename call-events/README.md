# Call Events — DevOps Assessment

A Go HTTP microservice for tracking call events, a Python script for summarizing JSONL files, and deployment configurations for Docker, OpenShift, and GitLab CI/CD.

## Prerequisites

- Go 1.22 or later
- Python 3
- Docker (for container testing)

## Local Setup and Testing

From the project root, run the automated Go tests and start the service:

```powershell
cd src
go test -v ./...
go run .
```

In a separate PowerShell terminal, test the API endpoints:

```powershell
Invoke-RestMethod http://localhost:8080/healthz
(Invoke-WebRequest -UseBasicParsing -Method Post -Uri http://localhost:8080/events -ContentType 'application/json' -Body '{"session_id":"call-123","event_type":"call.started"}').StatusCode
Invoke-RestMethod http://localhost:8080/stats
```

Expected results: a successful health check, HTTP 202 for the event submission, and a count of 1 for `call.started` on a fresh instance.

### Python Automation

Create an `events.jsonl` file in the project root with the following content:

```jsonl
{"session_id":"call-123","event_type":"call.started"}
invalid JSON
```

From the project root, run:

```powershell
python scripts/summary.py events.jsonl
python -m py_compile scripts/summary.py
```

Expected results: one valid event, one invalid line, and a count of 1 for `call.started`.

### Docker

Stop the locally running service before building and starting the container. Run the following commands from the project root:

```bash
docker build -t call-events:local .
docker run --rm -p 8080:8080 call-events:local
```

Verify the containerized service using the same API requests listed above.

## CI/CD and Deployment

The pipeline runs the automated Go tests and Python syntax validation, builds and pushes a container image to the GitLab Container Registry using the commit SHA as its tag, and allows manual production deployments from the default branch only.

The build job requires a Runner configured with access to Docker. Deployment requires the `OPENSHIFT_SERVER`, `OPENSHIFT_TOKEN`, and `OPENSHIFT_NAMESPACE` variables, appropriate deployment permissions, and registry access from the OpenShift cluster. Credentials must be managed through CI/CD variables rather than hardcoded in the source code.

## AI Usage

**Which AI tools did I use?**

I used ChatGPT to assist with code generation, simplify the implementation, and clarify the infrastructure components. I also used Claude within Visual Studio Code to review and refine the code.

**What did I verify independently?**

I ran the automated Go tests, started the service locally, and verified that it was listening on port 8080. I tested the API endpoints and their HTTP response codes, ran the Python script with valid and invalid input, and reviewed the infrastructure and CI/CD configurations against the assessment requirements.

**What issue, error, or limitation did I identify in the AI-generated solution?**

The initial solution introduced unnecessary complexity. I simplified the Go service and the CI/CD pipeline, replacing Docker-in-Docker with a preconfigured GitLab Runner that has access to Docker.
