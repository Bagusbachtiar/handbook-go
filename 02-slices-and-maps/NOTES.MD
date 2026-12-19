SLICE AND MAPS 

Slices and Maps are Go's two universal data structures for storing ANY kind of data in memory (users, orders, prices, database rows, or JSON objects).

Slice 
An ordered list of items (like an indexed array in PHP: [0, 1, 2...]).

• []int — A list of product prices or user IDs.
• []Note — A list of 50 job applications fetched from Neon Postgres (GetAllNotes).

Maps 
(map[key]value) — An unordered collection of key/value pairs (like an associative array in PHP: ['key' => 'value']).
• map[string]string — Storing URL short codes ("a4f91c" -> "https://google.com").
• map[int]User — Looking up a user profile instantly by their UserID (users[42]) without looping through a list.
• map[string]any — Building quick JSON responses (json.NewEncoder(w).Encode(map[string]string{"message": "Note Created!"})).