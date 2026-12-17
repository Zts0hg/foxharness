package hermetic

// ChatGPTStoreFormat identifies account files written by the current client.
const ChatGPTStoreFormat = "Vulpine-ChatGPT-Store-v1"

/* ChatGPTStore is a synthetic account file for testing direct input and output. */
const ChatGPTStore = `{"Format":"` + ChatGPTStoreFormat + `","Host":"urn:uuid:00000000-0000-4000-8000-000000000001",` +
	`"Accounts":{"one":{"ID":"one","Subject":"user","Email":"","Access":"fixture-only","Refresh":"sample","Scope":"","Expires":0,"Generation":1}}}`
