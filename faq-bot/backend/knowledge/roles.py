"""Role definitions shared by the generated beginner guides and offline FAQ answers."""

SIGNER_ROLES = (
    "A Gesture leaves your mark on a Performance Cycle. Whoever made the most recent "
    "Gesture is the **Last Signer**. The **Last CST Signer** made the most recent CST "
    "Gesture. An ETH Gesture can change the Last Signer while leaving the Last CST Signer unchanged."
)

FINALIZATION = (
    "When the clock reaches zero, only the Last Signer can finalize for the first 48 hours. "
    "After that, anyone can finalize. Whoever successfully finalizes receives the "
    "**Signature Allocation**. Until finalization, a new Gesture can still change the Last Signer "
    "and extend the stored deadline."
)

PARTICIPATION_CST = (
    "In V3, each Gesture after the first credits the preceding Last Signer with **Participation CST** "
    "in proportion to the time since the previous Gesture. This applies even if the same wallet makes "
    "both Gestures. If the Cycle finalizes without another Gesture, nobody receives "
    "Participation CST for that final interval."
)

OTHER_ALLOCATIONS = """- **Last CST Signer** receives Recognition CST and a Cosmic Signature NFT if the Cycle included a CST Gesture.
- **Endurance Champion** held the Last Signer position longest on a single Gesture.
- **Chrono-Warrior** held the Endurance Champion title for the longest continuous interval.
- **Stellar Selection** can allocate ETH or NFTs with Recognition CST.
- **Anchor Distributions** share ETH across anchored Cosmic Signature NFTs."""
