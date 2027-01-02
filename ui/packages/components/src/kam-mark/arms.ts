// The keyframes of the arms, shared by the gestures that raise them.

/** An arm raised high with a little bounce; side is 1 for the left arm and -1 for the right. */
export const armUp = (side: number): Keyframe[] => [
    { transform: "rotate(0)" },
    { transform: `rotate(${side * 150}deg)`, offset: 0.3 },
    { transform: `rotate(${side * 135}deg)`, offset: 0.5 },
    { transform: `rotate(${side * 155}deg)`, offset: 0.7 },
    { transform: "rotate(0)" },
]

/** An arm held out to the side, for a shrug. */
export const armOut = (side: number): Keyframe[] => [
    { transform: "rotate(0)" },
    { transform: `rotate(${side * 70}deg)`, offset: 0.35 },
    { transform: `rotate(${side * 70}deg)`, offset: 0.7 },
    { transform: "rotate(0)" },
]
