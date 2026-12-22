package services

import "testing"

// These are API-contract assertions that should be implemented in the
// controller/integration test layer using httptest and the project's real router.
//
// Required behavior:
//
// 1. No items parameter:
//      Result.Items == []
//      Result.Count == total location-subtree count
//
// 2. items=0 / items=false:
//      Result.Items == []
//      Result.Count remains total location-subtree count.
//      Listing filters must not turn Count into a filtered listing count.
//
// 3. items=1 / items=true with no limit:
//      len(Result.Items) <= 20
//
// 4. items=1&limit=5:
//      len(Result.Items) <= 5
//
// 5. Pagination:
//      Count does not change between pages.
//      Next page must not repeat the previous page's last listing.
//
// 6. amenities=10,27:
//      Every returned listing has BOTH amenity IDs.
//
// 7. property_type=1-2-4-5:
//      Every returned listing matches ANY one of those type IDs.
//
// 8. Multiple different filters:
//      Filters combine using AND.
//
// 9. San Francisco demo invariant (current seed):
//      Unfiltered subtree Count == 35.
//
// This placeholder is deliberately skipped until wired to the real router/DB.
// It prevents a fake "passing" integration test from claiming endpoint coverage.
func TestPropertyFilterAPIContract(t *testing.T) {
	t.Skip("wire this contract to the project's real Beego router/database test setup")
}
