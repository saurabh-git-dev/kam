package slack

// The ids of the actions, blocks and views of the bot and of Pilot's answers in Slack. They begin with pilot_ from
// before the bot had a name of its own, and stay as they are: messages already posted carry them, and their buttons
// still send them.
const (
	actionPrefix       = "pilot_"
	BotActionPrefix    = "pilot_do:"
	BotPickAction      = BotActionPrefix + "pick:"
	StatusActionPrefix = "pilot_status:"
	AnywayAction       = "pilot_anyway"
	// The blocks with the buttons of a card of one work item, which can be drawn again. Slack doesn't send back a
	// private message with a click, so the block is all that tells a card from a notification or a reply with the
	// same buttons.
	cardBlock               = "pilot_card"
	cardStatusBlock         = "pilot_card_status"
	choiceAction            = "pilot_choice"
	chooseUpdateAction      = "pilot_choose_update"
	commentAction           = "pilot_comment"
	connectAction           = "pilot_connect"
	createAction            = "pilot_create"
	createFromMessageAction = "pilot_create_from_message"
	detailsAction           = "pilot_details"
	editCommentAction       = "pilot_edit_comment"
	heldAction              = "pilot_held"
	linkAction              = "pilot_link"
	linkThreadAction        = "pilot_link_thread"
	listPageAction          = "pilot_list_page:"
	openAction              = "pilot_open"
	pickBlockPrefix         = "pilot_pick_"
	planAction              = "pilot_plan"
	refreshAction           = "pilot_refresh"
	shareAction             = "pilot_share"
	todoAction              = "pilot_todo"
	updateAction            = "pilot_update"
)
