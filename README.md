# GoAgentCore: Lightweight Agent Orchestration & Tool-Calling Runtime for Go

## The Problem & Who It Affects
The agentic-AI ecosystem is heavily dominated by Python frameworks (LangChain, LlamaIndex, CrewAI). However, many enterprise architectures, high-performance microservices, and infrastructure tools are built using compiled languages like Go. 

Developers who must use Go for concurrency, low memory footprints, and strict typing are often forced to either build clunky bridges to Python microservices or rewrite complex state-machines, tool-calling loops, and memory handlers from scratch. This creates friction and limits the adoption of agentic workflows in systems-level engineering.

## Why This Project Shape & Stack Was Chosen
We chose **Go (Golang)** to provide a native, dependency-light framework core. 
- **Interfaces over SDKs:** LLM integration is decoupled via a clean `LLMProvider` interface, allowing hot-swapping between mocked local fixtures, REST endpoints, or the Google Gemini API.
- **Concurrency:** Leverages Go routines and channels natively for parallel tool execution and agent sub-task delegation without heavy async frameworks.
- **No-API-Key Out of the Box:** Ships with deterministic fixture replay so you can test agent loops, tool routing, and guardrail error-recovery locally with zero configuration.

## Setup & Usage Instructions (Zero API Keys)

1. **Prerequisites:** Ensure Go 1.21 or higher is installed.
2. **Clone and Run the Demo:**
   ```bash
   go run cmd/main.go
   ```
   This will execute a multi-turn agent interaction using local fixtures that simulates a system diagnostics workflow, executing dynamic tool calls (like reading logs and checking system health) and resolving the goal.

3. **Run Unit Tests:**
   ```bash
   go test ./... -v
   ```

## Optional Real-LLM Adapter (Google Gemini)
While the core framework runs entirely on mock fixtures, a real Gemini adapter is provided using the standard Google GenAI REST patterns. To use it:
1. Set your environment variable:
   ```bash
   export GEMINI_API_KEY="your-actual-api-key"
   ```
2. Enable the live provider flag when executing (if implemented in your wiring):
   ```bash
   go run cmd/main.go --live
   ```
*(Note: The default execution mode remains completely offline and keyless).*
