package common

// SimulatedDesignReward is a server-computed part of a DIY pricing snapshot.
// Only the synchronous mock cashier consumes it. It is never a cash entitlement.
type SimulatedDesignReward struct {
	CreatorID     string `json:"creatorId"`
	DesignID      int64  `json:"designId"`
	PublicationID int64  `json:"publicationId"`
	BaseCents     int64  `json:"baseCents"`
	AmountCents   int64  `json:"amountCents"`
}
