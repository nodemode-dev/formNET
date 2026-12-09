package mcp

// confirmNote is what every tool that changes something tells the model
// about the window. FormNET itself holds the change until the person
// answers; this server cannot answer or skip the question.
const confirmNote = " FormNET also asks the person in its own window before it acts, whatever the MCP host decided: the call waits up to 90 seconds for that answer (deny, once, or always for this tool until FormNET stops), and nothing changes unless they allow it. With no FormNET window open the call is refused; ask the person to open FormNET."
