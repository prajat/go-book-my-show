# Step 1: Hold (acquire the seat)

Command:

```redis
SET seat:{movieID}:{seatID} {session_json} NX EX 420
```

- `NX` = only set if the key does not exist (this is the lock)
- `EX 420` = auto-expire after `x` minutes (the hold timeout)

**Key exists?**

- `NO` -> you win, seat is held for you
- `YES` -> someone else holds it -> `ErrSeatUnavailable`

This is atomic because Redis is single-threaded, so two simultaneous requests are serialised. Exactly one caller wins, no races.

# Step 2: Confirm (convert hold to permanent booking)

1. Look up session
2. Validate ownership (`userId` matches)
3. `PERSIST seat:{movieID}:{seatID}` -> removes the TTL (the key lives forever now — booked)
4. Update the JSON status from `held` -> `confirmed`

- `SetNX` is the lock
- The TTL is the safety net
