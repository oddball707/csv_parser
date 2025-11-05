# csv_parser
Go CSV parser for claim data

## Running Locally
Requires Go installed locally, optionally make

`make run`

Separately, you can use the following make targets to send test requests via curl

`make curl-validate`
`make curl-convert`
`make curl-process`

## Running Tests
`make test`

## Limitations
- Does not handle currency conversions
- Does not handle async processing
- Does not persist data, or keep any state

## LLM Use
Basic code completion only - chatgpt in vscode
