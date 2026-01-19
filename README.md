# Synctera Tech challenge

Context: 
This challenge is running in a simulated environment and is using a simple one file approach to understand how you think about and solve problems. The boundaries are that the results need to be accessible via curl, the code needs to compile and run within this environment, and the instructions to get the results should be clear. 

## Objectives

This challenge has two components: written and code. For the written, create a well formatted markdown document outlining your responses. Point form and succinct responses are valued.

### Written
- Review the existing code, what is the work that needs to be done in your opinion? How does this mock up / challenge exercise differ from what you would expect to see in the 'real world'? 
- Also use this document to highlight what you have done in the code (and why)

## Code
Please complete the following and build/test in this simulated environment
- Right now the project uses mock data, please externalize this so that the program can injest a JSON file as a source of mock transactions
- Add a command line option to be able to specify the data source, e.g: 
```
./main --transactions transactions.json
```
- Instead of displaying the PAN with GetTransactions it is preferred to only display the last four digits and replace the rest of the PAN with `*`; create a function to achieve this and ensure that all output is handled in this way
- Create an endpoint that returns the transactions ordered by descending posted_timestamp 
- Create a test for GetTransactions and your new functions
- Provide documentation for how to build, test, run your project

## Building and Running

### Prerequisites
- Go 1.14 or later

### Build
```bash
make
```

Or manually:
```bash
go build -o main .
```

### Run
Default (uses `transactions.json`):
```bash
./main
```

With custom transactions file:
```bash
./main --transactions /path/to/transactions.json
```

The server will start on port 8000.

### Testing
Run all tests:
```bash
go test -v
```

Run tests with coverage:
```bash
go test -v -cover
```

### API Endpoints

**GET /transactions**
Returns all transactions with masked PANs (last 4 digits only).

Example:
```bash
curl http://localhost:8000/transactions
```

**GET /transactions/sorted**
Returns transactions sorted by `posted_timestamp` in descending order (most recent first) with masked PANs.

Example:
```bash
curl http://localhost:8000/transactions/sorted
```

### Transactions JSON Format
The transactions file should be a JSON array of transaction objects. See `transactions.json` for an example format.