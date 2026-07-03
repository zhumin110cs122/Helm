# Helm Atomic Rollback Fix

## Fix: --atomic rollback triggers on post-upgrade hook timeout

### Problem
When performing a `helm upgrade --atomic`, if a post-upgrade hook times out, the
release is left in a `pending-upgrade` state instead of being automatically rolled
back. The atomic rollback mechanism is not triggered.

### Fix
Ensures that post-upgrade hook timeout during an atomic upgrade correctly triggers
the rollback mechanism, returning the release to its previous stable state rather
than leaving it in a stuck `pending-upgrade` state.

### Test
```bash
helm upgrade --atomic --timeout 30s my-release ./chart
```
