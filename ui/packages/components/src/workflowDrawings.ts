import type { IconInfoNameEnum } from "@kam/api"

// kam's own icons, drawn on a 24 grid with 2px round strokes. Each name is one of the server's icon table
// (internal/contracts/kit/icon), so a name without a drawing, or a drawing for a name that is gone, fails the type check.
// Marks in filled discs are cut out with a mask whose id starts with "kam-"; WorkflowIcon makes each id unique.
export const drawings: Record<IconInfoNameEnum, string> = {
    circle: '<circle cx="12" cy="12" r="9"/>',
    backlog: '<circle cx="12" cy="12" r="9" stroke-dasharray="2.6 3.05"/>',
    progress:
        '<circle cx="12" cy="12" r="9"/><path d="M12 12V6a6 6 0 0 1 0 12Z" fill="currentColor" stroke="none"/>',
    done: '<mask id="kam-done"><rect width="24" height="24" fill="#fff"/><g stroke="#000" stroke-width="2" fill="none"><path d="m8 12.2 2.7 2.7L16.2 9.4"/></g></mask><circle cx="12" cy="12" r="10" fill="currentColor" stroke="none" mask="url(#kam-done)"/>',
    cancel: '<mask id="kam-cancel"><rect width="24" height="24" fill="#fff"/><g stroke="#000" stroke-width="2" fill="none"><path d="m9 9 6 6m0-6-6 6"/></g></mask><circle cx="12" cy="12" r="10" fill="currentColor" stroke="none" mask="url(#kam-cancel)"/>',
    pause: '<circle cx="12" cy="12" r="9"/><path d="M10 9v6m4-6v6"/>',
    planned:
        '<circle cx="12" cy="12" r="9" stroke-dasharray="2.6 3.05"/><circle cx="12" cy="12" r="2.2" fill="currentColor" stroke="none"/>',
    started:
        '<circle cx="12" cy="12" r="9"/><path d="M12 12V6a6 6 0 0 1 6 6Z" fill="currentColor" stroke="none"/>',
    almost: '<circle cx="12" cy="12" r="9"/><path d="M12 12V6a6 6 0 1 1-6 6Z" fill="currentColor" stroke="none"/>',
    waiting:
        '<circle cx="12" cy="12" r="9"/><circle cx="8.5" cy="12" r="1.1" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1.1" fill="currentColor" stroke="none"/><circle cx="15.5" cy="12" r="1.1" fill="currentColor" stroke="none"/>',
    skipped: '<circle cx="12" cy="12" r="9"/><path d="M8.5 12h7"/>',
    blocked:
        '<mask id="kam-blocked"><rect width="24" height="24" fill="#fff"/><g stroke="#000" stroke-width="2.6" fill="none"><path d="M7.5 12h9"/></g></mask><circle cx="12" cy="12" r="10" fill="currentColor" stroke="none" mask="url(#kam-blocked)"/>',
    handoff: '<circle cx="12" cy="12" r="9"/><path d="M8.5 12h7m-3-3 3 3-3 3"/>',
    urgent: '<mask id="kam-urgent"><rect width="24" height="24" fill="#fff"/><g stroke="#000" stroke-width="2.4" fill="none"><path d="M12 7.5v5.2M12 16.3v.01"/></g></mask><circle cx="12" cy="12" r="10" fill="currentColor" stroke="none" mask="url(#kam-urgent)"/>',
    review: '<path d="M2.5 12S6 5 12 5s9.5 7 9.5 7-3.5 7-9.5 7-9.5-7-9.5-7Z"/><circle cx="12" cy="12" r="3"/>',
    inbox: '<path d="M3 13l2.6-7.1A1.5 1.5 0 0 1 7 5h10a1.5 1.5 0 0 1 1.4.9L21 13v5a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/><path d="M3 13h5l1.5 2.5h5L16 13h5"/>',
    ban: '<circle cx="12" cy="12" r="9"/><path d="m5.7 5.7 12.6 12.6"/>',
    question:
        '<path d="M20.5 11.5a8.5 8.5 0 0 1-12.3 7.6L3.5 20.5l1.4-4.7A8.5 8.5 0 1 1 20.5 11.5Z"/><path d="M9.8 9.2a2.3 2.3 0 0 1 4.4.9c0 1.5-2.2 2.1-2.2 2.1M12 15.3v.01"/>',
    clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.2 2"/>',
    tag: '<path d="M3 4v6.6a2 2 0 0 0 .6 1.4l8.4 8.4a2 2 0 0 0 2.8 0l5.6-5.6a2 2 0 0 0 0-2.8L12 3.6A2 2 0 0 0 10.6 3H4a1 1 0 0 0-1 1Z"/><circle cx="7.5" cy="7.5" r="1.3" fill="currentColor" stroke="none"/>',
    copy: '<rect x="8" y="8" width="13" height="13" rx="2"/><path d="M16 8V5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h3"/>',
    flag: '<path d="M5 21.5V3.5"/><path d="M5 4.5c4-2.5 7 2.5 14 0v9c-7 2.5-10-2.5-14 0"/>',
    bug: '<rect x="7" y="8" width="10" height="13" rx="5"/><path d="M9 8.5V7a3 3 0 0 1 6 0v1.5M12 12.5V21M3 13.5h4M17 13.5h4M4 7.5l3 2.5M20 7.5 17 10M4 20.5l3-2.5M20 20.5 17 18"/>',
    star: '<path d="m12 3 2.8 5.7 6.2.9-4.5 4.4 1.1 6.2L12 17.3l-5.6 2.9 1.1-6.2L3 9.6l6.2-.9Z"/>',
    lightbulb:
        '<path d="M9.5 18h5M10.5 21h3"/><path d="M8.5 14.5a6 6 0 1 1 7 0c-.8.6-1.5 1.5-1.5 2.5v1h-4v-1c0-1-.7-1.9-1.5-2.5Z"/>',
    sparkles:
        '<path d="M10 3l1.6 4.4L16 9l-4.4 1.6L10 15l-1.6-4.4L4 9l4.4-1.6Z"/><path d="M18 14l.8 2.2L21 17l-2.2.8L18 20l-.8-2.2L15 17l2.2-.8Z"/>',
    "list-todo":
        '<rect x="3" y="4" width="6" height="6" rx="1"/><path d="m3.5 17 2 2 3.5-4M13 7h8M13 12h8M13 18h8"/>',
    calendar: '<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M3 10h18M8 3v4M16 3v4"/>',
    target: '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="5"/><circle cx="12" cy="12" r="1.3" fill="currentColor" stroke="none"/>',
    goal: '<path d="M20.6 9.5A9 9 0 1 1 14.5 3.4"/><path d="M16.8 10.5A5 5 0 1 1 13.5 7.2"/><path d="m12 12 7.5-7.5M17 4h3v3"/>',
    milestone: '<path d="M12 21.5v-9M12 6V3"/><path d="M5 6h12l3 3.2-3 3.3H5Z"/>',
    map: '<path d="M3 6.5 9 4l6 2.5L21 4v13.5L15 20l-6-2.5L3 20Z"/><path d="M9 4v13.5M15 6.5V20"/>',
    compass: '<circle cx="12" cy="12" r="9"/><path d="m15.5 8.5-2 5-5 2 2-5Z"/>',
    bookmark: '<path d="M6.5 3h11a1 1 0 0 1 1 1v17L12 16.8 5.5 21V4a1 1 0 0 1 1-1Z"/>',
    telescope:
        '<path d="m3.5 12.5 12-6.5 2.3 4.3-12 6.5Z"/><path d="m15.5 6 2.2-1.2 3 5.5-2.2 1.2"/><path d="M10.5 15 7.5 21M12 14.2l3 6.8"/>',
    code: '<path d="m8 7-5 5 5 5M16 7l5 5-5 5M14 4l-4 16"/>',
    branch: '<circle cx="6" cy="5" r="2"/><circle cx="6" cy="19" r="2"/><circle cx="18" cy="7" r="2"/><path d="M6 7v10M18 9v1a5 5 0 0 1-5 5H9a3 3 0 0 0-3 2"/>',
    "pull-request":
        '<circle cx="6" cy="5.5" r="2.5"/><circle cx="6" cy="18.5" r="2.5"/><circle cx="18" cy="18.5" r="2.5"/><path d="M6 8v8M18 16V9a2 2 0 0 0-2-2h-4M14 4.5 11.5 7 14 9.5"/>',
    "draft-pr":
        '<circle cx="6" cy="5.5" r="2.5"/><circle cx="6" cy="18.5" r="2.5"/><circle cx="18" cy="18.5" r="2.5"/><path d="M6 8v8M18 13v.5M18 9v.5M18 5v.5"/>',
    merge: '<circle cx="6" cy="5.5" r="2.5"/><circle cx="6" cy="18.5" r="2.5"/><circle cx="18" cy="12" r="2.5"/><path d="M6 8v8M7.5 7.8c1.6 2.8 4.2 4.2 8 4.2"/>',
    hammer: '<path d="m13 8-9 9a1.8 1.8 0 0 0 2.5 2.5L15.5 10.5"/><path d="M10.5 6 14.5 3l7 7-3 4Z"/>',
    wrench: '<path d="M15 3.2a5 5 0 0 0-4.6 7L3.8 16.8a2.1 2.1 0 0 0 3 3l6.6-6.6A5 5 0 0 0 20.8 9l-3 3-3.3-.5-.5-3.3 3-3a5 5 0 0 0-2-2Z"/>',
    construction:
        '<rect x="2.5" y="7" width="19" height="7" rx="1"/><path d="M8 7l-3.5 7M14 7l-3.5 7M20 7l-3.5 7M5.5 14v7M18.5 14v7M5.5 7V4M18.5 7V4"/>',
    palette:
        '<path d="M12 3a9 9 0 0 0 0 18c1.4 0 2-1 2-2 0-1.5-1.5-1.8-1.5-3s1-2 2.5-2H18a3 3 0 0 0 3-3c0-4.4-4-8-9-8Z"/><circle cx="7.5" cy="11" r="1.1" fill="currentColor" stroke="none"/><circle cx="10" cy="7" r="1.1" fill="currentColor" stroke="none"/><circle cx="15" cy="7.5" r="1.1" fill="currentColor" stroke="none"/>',
    pen: '<path d="M12 20.5h9"/><path d="M16 4.5a2.1 2.1 0 0 1 3 3L8 18.5l-4 1 1-4Z"/>',
    document:
        '<path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9Z"/><path d="M14 3v6h6M8 13h8M8 17h5"/>',
    notebook:
        '<rect x="5" y="3" width="14" height="18" rx="2"/><path d="M3 7.5h4M3 12h4M3 16.5h4M11 8h4"/>',
    puzzle: '<path d="M4 7h4a2 2 0 1 1 4 0h4v4a2 2 0 1 1 0 4v4H4v-4a2 2 0 1 0 0-4Z"/>',
    blocks: '<rect x="3" y="13" width="8" height="8" rx="1.5"/><rect x="13" y="13" width="8" height="8" rx="1.5"/><rect x="13" y="3" width="8" height="8" rx="1.5"/><rect x="3" y="3" width="8" height="8" rx="1.5" stroke-dasharray="2 2.5"/>',
    layers: '<path d="m12 3 9 5-9 5-9-5Z"/><path d="m3 12.5 9 5 9-5M3 16.5l9 5 9-5"/>',
    database:
        '<ellipse cx="12" cy="5.5" rx="8" ry="2.5"/><path d="M4 5.5v13c0 1.4 3.6 2.5 8 2.5s8-1.1 8-2.5v-13M4 12c0 1.4 3.6 2.5 8 2.5s8-1.1 8-2.5"/>',
    bot: '<rect x="4" y="8" width="16" height="12" rx="3"/><path d="M12 8V4.5M2 13v3M22 13v3M9 13v1.5M15 13v1.5"/><circle cx="12" cy="3.5" r="1.2" fill="currentColor" stroke="none"/>',
    brain: '<path d="M12 5a3 3 0 0 0-5.6-1.5A3 3 0 0 0 4 8a3.5 3.5 0 0 0 .5 6.5A3 3 0 0 0 8 19a3 3 0 0 0 4 1Z"/><path d="M12 5a3 3 0 0 1 5.6-1.5A3 3 0 0 1 20 8a3.5 3.5 0 0 1-.5 6.5A3 3 0 0 1 16 19a3 3 0 0 1-4 1ZM12 5v15"/>',
    zap: '<path d="M13 2.5 4 14h7l-1 7.5L19 10h-7Z"/>',
    workflow:
        '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/><path d="M6.5 10v4a3 3 0 0 0 3 3H14"/>',
    search: '<circle cx="10.5" cy="10.5" r="6.5"/><path d="m20 20-4.8-4.8"/>',
    "scan-eye":
        '<path d="M3 7.5V5a2 2 0 0 1 2-2h2.5M16.5 3H19a2 2 0 0 1 2 2v2.5M21 16.5V19a2 2 0 0 1-2 2h-2.5M7.5 21H5a2 2 0 0 1-2-2v-2.5"/><path d="M6.5 12s2-3.5 5.5-3.5 5.5 3.5 5.5 3.5-2 3.5-5.5 3.5S6.5 12 6.5 12Z"/><circle cx="12" cy="12" r="1.1" fill="currentColor" stroke="none"/>',
    flask: '<path d="M9 3h6M10 3v6l-5.5 9.5A1.7 1.7 0 0 0 6 21h12a1.7 1.7 0 0 0 1.5-2.5L14 9V3M7 15h10"/>',
    "test-tube": '<path d="M8 3h8M15 3v13a3 3 0 0 1-6 0V3M9 11h6"/>',
    microscope:
        '<path d="M6 21h12M9 17.5h6"/><path d="M8.5 3.5h3l1 8h-5Z"/><path d="M10 11.5v2M14.5 8a5 5 0 0 1 1.5 9.5"/>',
    "shield-check":
        '<path d="M12 3 4 6v6c0 5 3.5 8 8 9 4.5-1 8-4 8-9V6Z"/><path d="m8.5 12 2.5 2.5 4.5-5"/>',
    "badge-check":
        '<path d="m12 2.5 2.4 1.6 2.9-.1 1 2.7 2.3 1.8-.8 2.8.8 2.8-2.3 1.8-1 2.7-2.9-.1L12 21.5l-2.4-1.6-2.9.1-1-2.7-2.3-1.8.8-2.8-.8-2.8 2.3-1.8 1-2.7 2.9.1Z"/><path d="m8.5 12 2.5 2.5 4.5-5"/>',
    "clipboard-check":
        '<rect x="8" y="2.5" width="8" height="4" rx="1"/><path d="M16 4.5h2a2 2 0 0 1 2 2V19a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6.5a2 2 0 0 1 2-2h2M9 14l2 2 4-4"/>',
    "list-checks": '<path d="m3 6 2 2 3.5-3.5M3 16l2 2 3.5-3.5M13 7h8M13 17h8"/>',
    alarm: '<circle cx="12" cy="13" r="8"/><path d="M12 9v4l2.5 1.5M5 3 2 6M19 3l3 3M6.5 19.5 5 21M17.5 19.5 19 21"/>',
    hourglass:
        '<path d="M5 3h14M5 21h14M7 3v2.5c0 2.5 5 4 5 6.5 0-2.5 5-4 5-6.5V3M7 21v-2.5c0-2.5 5-4 5-6.5 0 2.5 5 4 5 6.5V21"/>',
    timer: '<circle cx="12" cy="14" r="8"/><path d="M10 2h4M12 6V2M12 14l3-3"/>',
    lock: '<rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/>',
    hand: '<path d="M18 11V6a1.5 1.5 0 0 0-3 0M15 10V4.5a1.5 1.5 0 0 0-3 0V10M12 9.5V5.5a1.5 1.5 0 0 0-3 0V14"/><path d="M18 8a1.5 1.5 0 0 1 3 0v6a8 8 0 0 1-8 8h-1a7 7 0 0 1-5-2.2l-3.6-4a1.6 1.6 0 0 1 2.3-2.2L9 14"/>',
    snowflake:
        '<path d="M12 2v20M3.3 7l17.4 10M3.3 17l17.4-10M9.5 3.5l2.5 2 2.5-2M9.5 20.5l2.5-2 2.5 2"/>',
    moon: '<path d="M20 14.5A8 8 0 0 1 9.5 4 8 8 0 1 0 20 14.5Z"/>',
    coffee: '<path d="M4 8h13v6a5 5 0 0 1-5 5H9a5 5 0 0 1-5-5Z"/><path d="M17 9h1.5a2.5 2.5 0 0 1 0 5H17M7 2.5V5M10.5 2.5V5M14 2.5V5"/>',
    bell: '<path d="M6 8a6 6 0 0 1 12 0c0 7 3 8.5 3 8.5H3S6 15 6 8"/><path d="M10.3 20a2 2 0 0 0 3.4 0"/>',
    mail: '<rect x="2.5" y="5" width="19" height="14" rx="2"/><path d="m3 6.5 9 6.5 9-6.5"/>',
    rocket: '<path d="M12 15.5 8.5 12C10 7 14 3.5 20.5 3.5 20.5 10 17 14 12 15.5Z"/><path d="M8.5 12H5l2-4h4.5M12 15.5V19l4-2v-4.5M5.5 16.5c-1.5 1-2 4-2 4s3-.5 4-2"/><circle cx="15.5" cy="8.5" r="1.3"/>',
    package:
        '<path d="M12 21.5 3.5 17V7L12 2.5 20.5 7v10Z"/><path d="M3.5 7 12 11.5 20.5 7M12 11.5v10M7.8 4.8l8.5 4.5"/>',
    truck: '<path d="M2 6a1 1 0 0 1 1-1h11v11.5H2Z"/><path d="M14 9h4l3 3.5v4H14"/><circle cx="6.5" cy="18" r="2"/><circle cx="17.5" cy="18" r="2"/>',
    ship: '<path d="M3 15.5 5 20c4 1.5 10 1.5 14 0l2-4.5Z"/><path d="M6 15.5V10h12v5.5M12 10V3M9 6h6"/>',
    plane: '<path d="M12 2.5c1 0 1.5 1 1.5 2.5v4.5l7.5 4.5v2l-7.5-2.5V18l2.5 2v1.5l-4-1-4 1V20l2.5-2v-4.5L3 16v-2l7.5-4.5V5c0-1.5.5-2.5 1.5-2.5Z"/>',
    upload: '<path d="M7 18a4.5 4.5 0 0 1-.5-9A6 6 0 0 1 18 8.5a4.5 4.5 0 0 1-1 9.5"/><path d="M12 12v9M8.5 15.5 12 12l3.5 3.5"/>',
    server: '<rect x="3" y="3" width="18" height="8" rx="2"/><rect x="3" y="13" width="18" height="8" rx="2"/><path d="M7 7h.01M7 17h.01"/>',
    globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.5 3.8 5.5 3.8 9s-1.3 6.5-3.8 9c-2.5-2.5-3.8-5.5-3.8-9S9.5 5.5 12 3Z"/>',
    send: '<path d="M21 3 3 10.5l7 3 3 7Z"/><path d="m21 3-11 10.5"/>',
    check: '<path d="M4.5 12.5 9.5 17.5 19.5 6.5"/>',
    "check-check": '<path d="M2 12.5 6.5 17 15 7.5M11.5 16l1 1L21 7.5"/>',
    trophy: '<path d="M7 4h10v5a5 5 0 0 1-10 0Z"/><path d="M7 6H4a3 3 0 0 0 3 4.5M17 6h3a3 3 0 0 1-3 4.5M12 14v4M8 21h8M9.5 18h5"/>',
    party: '<path d="M3 21 8 8l8 8Z"/><path d="M14 4c0 1.5 1 2.5 2.5 2.5M20 10c-1.5 0-2.5 1-2.5 2.5M13 8.5l3-3M18 3v.01M21 6v.01M15.5 2v.01"/>',
    award: '<circle cx="12" cy="9" r="6"/><path d="M8.5 14 7 21.5l5-2.5 5 2.5L15.5 14"/>',
    crown: '<path d="M3 7l4.5 4.5L12 4l4.5 7.5L21 7l-2 11H5Z"/><path d="M5 21h14"/>',
    gem: '<path d="M6 3h12l4 6-10 12L2 9Z"/><path d="M2 9h20M9.5 3 8 9l4 12 4-12-1.5-6"/>',
    archive:
        '<rect x="2.5" y="3.5" width="19" height="5" rx="1"/><path d="M4 8.5V19a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8.5M10 12.5h4"/>',
    heart: '<path d="M12 20.5s-8.5-5-8.5-11A4.5 4.5 0 0 1 12 7a4.5 4.5 0 0 1 8.5 2.5c0 6-8.5 11-8.5 11Z"/>',
    "thumbs-up":
        '<path d="M7 10v11M7 10l4-7.5a2.5 2.5 0 0 1 3 2.8L13.5 9H19a2 2 0 0 1 2 2.3l-1.3 7.5a2.5 2.5 0 0 1-2.5 2.2H4a1 1 0 0 1-1-1v-9a1 1 0 0 1 1-1Z"/>',
    warning:
        '<path d="M10.3 4 2.5 17.5A2 2 0 0 0 4.2 20.5h15.6a2 2 0 0 0 1.7-3L13.7 4a2 2 0 0 0-3.4 0Z"/><path d="M12 9.5v4M12 17h.01"/>',
    flame: '<path d="M12 21.5a7 7 0 0 0 7-7c0-4-3-6.5-4-10-2 1-3.5 3.5-3 6-1.5-1-2-2.5-2-4-2.5 2-5 5-5 8a7 7 0 0 0 7 7Z"/>',
    siren: '<path d="M7 18v-6a5 5 0 0 1 10 0v6M4 18h16v3H4ZM12 2.5v2M4.5 5.5 6 7M19.5 5.5 18 7"/>',
    "stop-sign":
        '<path d="M8.3 2.5h7.4l5.8 5.8v7.4l-5.8 5.8H8.3l-5.8-5.8V8.3Z"/><path d="m9 9 6 6M15 9l-6 6"/>',
    undo: '<path d="M9 14 4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11"/>',
    reopen: '<path d="M20.5 11A8.5 8.5 0 0 0 5 6.5L3 8.5M3.5 13A8.5 8.5 0 0 0 19 17.5l2-2"/><path d="M3 3.5v5h5M21 20.5v-5h-5"/>',
    repeat: '<path d="m17 2.5 3.5 3.5L17 9.5"/><path d="M3.5 11.5V10a4 4 0 0 1 4-4h13M7 21.5 3.5 18 7 14.5"/><path d="M20.5 12.5V14a4 4 0 0 1-4 4h-13"/>',
    trash: '<path d="M3.5 6h17M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2M5.5 6l1 13.5a2 2 0 0 0 2 2h7a2 2 0 0 0 2-2L18.5 6M10 10.5V17M14 10.5V17"/>',
    users: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20.5a6.5 6.5 0 0 1 13 0M16 4.6a3.5 3.5 0 0 1 0 6.8M18.5 14.5a6.5 6.5 0 0 1 3 6"/>',
    "user-check": '<circle cx="10" cy="8" r="4"/><path d="M3 21a7 7 0 0 1 12-4.9M16 19l2 2 4-4"/>',
    message: '<path d="M20.5 15a2 2 0 0 1-2 2H8l-4.5 4V5a2 2 0 0 1 2-2h13a2 2 0 0 1 2 2Z"/>',
    megaphone:
        '<path d="M3 10v4a1 1 0 0 0 1 1h3l8 5V4L7 9H4a1 1 0 0 0-1 1Z"/><path d="M19 9a3.5 3.5 0 0 1 0 6M8 15l1.5 6"/>',
    scale: '<path d="M12 3v18M7 21h10M4 7h16"/><path d="M6.5 7 3 14a3.5 3.5 0 0 0 7 0ZM17.5 7 14 14a3.5 3.5 0 0 0 7 0Z"/>',
    key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.7 12.3 9.8-9.8M17 6l3 3M14.5 8.5l2 2"/>',
    link: '<path d="M10 14a4.5 4.5 0 0 0 6.4 0l3.2-3.2a4.5 4.5 0 0 0-6.4-6.4l-1 1"/><path d="M14 10a4.5 4.5 0 0 0-6.4 0l-3.2 3.2a4.5 4.5 0 0 0 6.4 6.4l1-1"/>',
    pin: '<path d="M12 16.5V22M8.5 3h7M9.5 3v6L6 13v3.5h12V13l-3.5-4V3"/>',
    chart: '<path d="M3 3v16.5A1.5 1.5 0 0 0 4.5 21H21"/><path d="m7 15 4-5 3.5 3L20 6.5"/>',
    gauge: '<path d="M3.5 17a9 9 0 1 1 17 0"/><path d="m12 14 4-5"/><circle cx="12" cy="14" r="1.6" fill="currentColor" stroke="none"/>',
    sprout: '<path d="M12 21v-9"/><path d="M12 12C12 7.5 9 5 4 5c0 4.5 3 7 8 7ZM12 12c0-3.5 2.5-6 7-6 0 3.5-2.5 6-7 6Z"/>',
    ticket: '<path d="M3 6h18v4a2 2 0 0 0 0 4v4H3v-4a2 2 0 0 0 0-4Z"/><path d="M14.5 6v2M14.5 11v2M14.5 16v2"/>',
    cart: '<circle cx="9" cy="20" r="1.3"/><circle cx="18" cy="20" r="1.3"/><path d="M2.5 3h3l2.3 11.2a1.5 1.5 0 0 0 1.5 1.3h8.6a1.5 1.5 0 0 0 1.5-1.2L21 7H6.3"/>',
    money: '<rect x="2.5" y="6" width="19" height="12" rx="2"/><circle cx="12" cy="12" r="2.5"/><path d="M6 9.5v.01M18 14.5v.01"/>',
}
