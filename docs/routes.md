# Routes

Written by `KAM_UPDATE_ROUTES=1 go test ./internal/core -run TestRoutesDocument`. Do not edit.

Every address, by area, with the file and handler that answers it, what it reads and what it answers. A route of
core goes `internal/core/router.go` → `internal/core/<area>/routes.go` → the handler in
`handlers*.go` → the service in `service*.go` → its SQL in `<area>.sql`. A route of an integration is in its own folder,
`internal/integrations/<vendor>`, mounted by `internal/core/providers.go`.

## ai

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/integrations/ai/registry/:kind` | `internal/core/ai/handlers_models.go` `ListModels` |  | 200 base.Page[core/ai.Model] |
| POST `/api/v1/integrations/ai/registry/:kind` | `internal/core/ai/handlers_models.go` `AddModel` | ai.ModelInput | 201 ai.AddModelAnswer |
| POST `/api/v1/integrations/ai/registry/:kind/defaults` | `internal/core/ai/handlers_models.go` `LoadDefaultModels` |  | 200 ai.LoadDefaultsAnswer |
| POST `/api/v1/integrations/ai/registry/:kind/models/:model` | `internal/core/ai/handlers_models.go` `ChangeModel` | ai.ModelInput | 204 |
| POST `/api/v1/integrations/ai/registry/:kind/models/:model/remove` | `internal/core/ai/handlers_models.go` `RemoveModel` |  | 204 |
| GET `/api/v1/integrations/ai/usage` | `internal/core/ai/handlers_usage.go` `Usage` | ai.UsageQuery | 200 ai.UsageAnswer |
| GET `/api/v1/integrations/ai/accounts/:kind` | `internal/core/ai/handlers_accounts.go` `ListAccounts` |  | 200 base.Page[core/ai.Account] |
| POST `/api/v1/integrations/ai/accounts/:kind` | `internal/core/ai/handlers_accounts.go` `AddAccount` | ai.AccountInput | 201 ai.AddAccountAnswer |
| POST `/api/v1/integrations/ai/accounts/:kind/order` | `internal/core/ai/handlers_accounts.go` `OrderAccounts` | ai.OrderAccountsInput | 204 |
| POST `/api/v1/integrations/ai/accounts/:kind/:account` | `internal/core/ai/handlers_accounts.go` `ChangeAccount` | ai.AccountInput | 204 |
| POST `/api/v1/integrations/ai/accounts/:kind/:account/check` | `internal/core/ai/handlers_accounts.go` `CheckAccount` |  | 204 |
| POST `/api/v1/integrations/ai/accounts/:kind/:account/remove` | `internal/core/ai/handlers_accounts.go` `RemoveAccount` |  | 204 |

## auth

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/auth/options` | `internal/core/accounts/handlers_sign_in.go` `SignInOptions` |  | 200 accounts.SignInOptionsAnswer |
| POST `/api/auth/login` | `internal/core/accounts/handlers_sign_in.go` `Login` | accounts.LoginInput | 200 accounts.NextStep, 204 |
| POST `/api/auth/password-link` | `internal/core/accounts/handlers_password.go` `ShowPasswordLink` | accounts.ShowPasswordLinkInput | 200 accounts.ShowPasswordLinkAnswer |
| POST `/api/auth/password` | `internal/core/accounts/handlers_password.go` `UsePasswordLink` | accounts.UsePasswordLinkInput | 200 accounts.UsePasswordLinkAnswer, 204 |
| POST `/api/auth/forgot` | `internal/core/accounts/handlers_password.go` `ForgotPassword` | accounts.ForgotPasswordInput | 204 |
| GET `/api/auth/setup` | `internal/core/accounts/handlers_setup.go` `ShowSetup` |  | 200 accounts.ShowSetupAnswer |
| POST `/api/auth/setup` | `internal/core/accounts/handlers_setup.go` `SetupRoot` | accounts.SetupRootInput | 200 accounts.NextStep, 204 |
| POST `/api/auth/setup/backups` | `internal/core/accounts/handlers_setup_restore.go` `SetupBackups` | accounts.SetupRestoreInput | 200 base.Page[core/backups.Backup] |
| POST `/api/auth/setup/check` | `internal/core/accounts/handlers_setup_restore.go` `SetupCheck` | accounts.SetupRestoreInput | 200 accounts.SetupCheckAnswer |
| POST `/api/auth/setup/restore` | `internal/core/accounts/handlers_setup_restore.go` `SetupRestore` | accounts.SetupRestoreInput | 202 |
| GET `/api/auth/pending-link` | `internal/core/accounts/handlers_pending_link.go` `PendingLink` |  | 200 accounts.PendingLinkAnswer, 204 |
| POST `/api/auth/pending-link/cancel` | `internal/core/accounts/handlers_pending_link.go` `CancelPendingLink` |  | 204 |
| POST `/api/auth/step/code` | `internal/core/accounts/handlers_two_step.go` `StepCode` | accounts.CodeInput | 204 |
| POST `/api/auth/step/email` | `internal/core/accounts/handlers_two_step.go` `StepMail` |  | 204 |
| POST `/api/auth/step/passkey` | `internal/core/accounts/handlers_two_step.go` `StepAskPasskey` |  | 200 accounts.PasskeyOptions |
| POST `/api/auth/step/passkey/use` | `internal/core/accounts/handlers_two_step.go` `StepUsePasskey` | accounts.UsePasskeyInput | 204 |
| POST `/api/auth/step/setup` | `internal/core/accounts/handlers_two_step.go` `StepSetup` |  | 200 accounts.AppSetup |
| POST `/api/auth/step/confirm` | `internal/core/accounts/handlers_two_step.go` `StepConfirm` | accounts.CodeInput | 200 accounts.RecoveryCodes |
| POST `/api/auth/step/passkey/new` | `internal/core/accounts/handlers_two_step.go` `StepOfferPasskey` |  | 200 accounts.PasskeyOptions |
| POST `/api/auth/step/passkey/add` | `internal/core/accounts/handlers_two_step.go` `StepAddPasskey` | accounts.AddPasskeyInput | 200 accounts.RecoveryCodes |
| GET `/api/auth/oidc/start/:provider` | `internal/core/accounts/handlers_sign_in.go` `StartSignIn` |  | 302, 303 |
| GET `/api/auth/oidc/callback` | `internal/core/accounts/handlers_sign_in.go` `FinishSignIn` |  | 303 |
| POST `/api/auth/oidc/logout/:provider` | `internal/core/accounts/handlers_oauth.go` `BackChannelLogout` |  | 200 |
| GET `/api/auth/google/start/:provider` | `internal/core/accounts/handlers_sign_in.go` `StartSignIn` |  | 302, 303 |
| GET `/api/auth/google/callback` | `internal/core/accounts/handlers_sign_in.go` `FinishSignIn` |  | 303 |
| GET `/api/auth/github/start/:provider` | `internal/core/accounts/handlers_sign_in.go` `StartSignIn` |  | 302, 303 |
| GET `/api/auth/github/callback` | `internal/core/accounts/handlers_sign_in.go` `FinishSignIn` |  | 303 |
| GET `/.well-known/oauth-authorization-server` | `internal/core/accounts/handlers_oauth.go` `DescribeSignIn` |  | 200 accounts.DescribeSignInAnswer |
| GET `/.well-known/oauth-protected-resource` | `internal/core/accounts/handlers_oauth.go` `DescribeResource` |  | 200 accounts.DescribeResourceAnswer |
| GET `/.well-known/oauth-protected-resource/mcp` | `internal/core/accounts/handlers_oauth.go` `DescribeResource` |  | 200 accounts.DescribeResourceAnswer |
| GET `/api/oauth/authorize` | `internal/core/accounts/handlers_oauth.go` `OpenAuthorization` |  | 302 |
| GET `/api/oauth/continue` | `internal/core/accounts/handlers_oauth.go` `ContinueSession` | accounts.ContinueSessionQuery | 302, 401 accounts.OAuthError |
| POST `/api/oauth/logout` | `internal/core/accounts/handlers_oauth.go` `Logout` | accounts.LogoutInput | 200 accounts.LogoutAnswer, 204 |
| POST `/api/oauth/token` | `internal/core/accounts/handlers_oauth.go` `OAuthToken` | application/x-www-form-urlencoded | 200 accounts.OAuthTokenAnswer, 400 accounts.OAuthError, 401 accounts.OAuthError |
| POST `/api/oauth/revoke` | `internal/core/accounts/handlers_oauth.go` `OAuthRevoke` | application/x-www-form-urlencoded | 200, 400 accounts.OAuthError, 401 accounts.OAuthError |
| GET `/api/calendar/:token` | `internal/core/calendar/handlers_calendar.go` `Calendar` |  | 200 text/calendar |
| GET `/api/me` | `internal/core/accounts/handlers_me.go` `ShowMe` |  | 200 accounts.ShowMeAnswer, 302 |
| POST `/api/time-zone` | `internal/core/accounts/handlers_time_zone.go` `SetTimeZone` | accounts.SetTimeZoneInput | 200 accounts.SetTimeZoneAnswer |
| GET `/api/time-zones` | `internal/core/accounts/handlers_time_zone.go` `TimeZones` |  | 200 base.Page[string] |
| GET `/api/sessions` | `internal/core/accounts/handlers_sessions.go` `MySessions` |  | 200 base.Page[core/accounts.Session] |
| POST `/api/sessions/:session/remove` | `internal/core/accounts/handlers_sessions.go` `EndMySession` |  | 204 |
| POST `/api/sessions/remove-others` | `internal/core/accounts/handlers_sessions.go` `EndMyOtherSessions` |  | 204 |
| GET `/api/two-step` | `internal/core/accounts/handlers_two_step.go` `TwoStep` |  | 200 accounts.TwoStepAnswer |
| GET `/api/sign-in-providers` | `internal/core/accounts/handlers_sign_in.go` `MyProviders` |  | 200 accounts.MyProvidersAnswer |
| POST `/api/sign-in-providers/:provider/remove` | `internal/core/accounts/handlers_sign_in.go` `UnlinkMyProvider` |  | 204 |
| POST `/api/sign-in-providers/:provider/link` | `internal/core/accounts/handlers_sign_in.go` `LinkMyProvider` |  | 200 accounts.LinkMyProviderAnswer |
| POST `/api/password-link` | `internal/core/accounts/handlers_sign_in.go` `MyPasswordLink` |  | 200 accounts.MyPasswordLinkAnswer |
| POST `/api/two-step/prove` | `internal/core/accounts/handlers_two_step.go` `TwoStepProve` | accounts.TwoStepProveInput | 204 |
| POST `/api/two-step/passkey` | `internal/core/accounts/handlers_two_step.go` `TwoStepAskPasskey` |  | 200 accounts.PasskeyOptions |
| POST `/api/two-step/passkey/use` | `internal/core/accounts/handlers_two_step.go` `TwoStepUsePasskey` | accounts.UsePasskeyInput | 204 |
| POST `/api/two-step/sign-in-again/:provider` | `internal/core/accounts/handlers_sign_in_again.go` `SignInAgain` |  | 200 accounts.LinkMyProviderAnswer |
| POST `/api/two-step/email` | `internal/core/accounts/handlers_two_step.go` `TwoStepMail` |  | 204 |
| POST `/api/two-step/setup` | `internal/core/accounts/handlers_two_step.go` `TwoStepSetup` |  | 200 accounts.AppSetup |
| POST `/api/two-step/confirm` | `internal/core/accounts/handlers_two_step.go` `TwoStepConfirm` | accounts.CodeInput | 200 accounts.RecoveryCodes |
| POST `/api/two-step/passkey/new` | `internal/core/accounts/handlers_two_step.go` `TwoStepOfferPasskey` |  | 200 accounts.PasskeyOptions |
| POST `/api/two-step/passkey/add` | `internal/core/accounts/handlers_two_step.go` `TwoStepAddPasskey` | accounts.AddPasskeyInput | 200 accounts.RecoveryCodes |
| POST `/api/two-step/recovery` | `internal/core/accounts/handlers_two_step.go` `TwoStepRecovery` |  | 200 accounts.RecoveryCodes |
| POST `/api/two-step/prefer` | `internal/core/accounts/handlers_two_step.go` `TwoStepPrefer` | accounts.TwoStepPreferInput | 204 |
| POST `/api/two-step/remove` | `internal/core/accounts/handlers_two_step.go` `TwoStepRemove` | accounts.RemoveStepInput | 204 |
| GET `/api/calendar-link` | `internal/core/calendar/handlers_calendar.go` `CalendarLink` |  | 200 calendar.CalendarLinkAnswer |
| POST `/api/calendar-link` | `internal/core/calendar/handlers_calendar.go` `NewCalendarLink` |  | 200 calendar.NewCalendarLinkAnswer |
| POST `/api/calendar-link/remove` | `internal/core/calendar/handlers_calendar.go` `RemoveCalendarLink` |  | 204 |
| GET `/api/oauth/request` | `internal/core/apps/handlers_apps.go` `ShowAuthorization` |  | 200 apps.RedirectAnswer |
| POST `/api/oauth/approve` | `internal/core/apps/handlers_apps.go` `ApproveApp` | apps.ApproveAppInput | 200 apps.RedirectAnswer |
| GET `/api/connected-apps` | `internal/core/apps/handlers_apps.go` `ConnectedApps` |  | 200 base.Page[core/apps.ConnectedApp] |
| POST `/api/connected-apps/:app` | `internal/core/apps/handlers_apps.go` `ChangeConnectedApp` | apps.ChangeConnectedAppInput | 204 |
| GET `/api/own-apps` | `internal/core/apps/handlers_own_apps.go` `OwnApps` |  | 200 apps.OwnAppsAnswer |
| POST `/api/own-apps` | `internal/core/apps/handlers_own_apps.go` `SaveOwnApp` | apps.SaveOwnAppInput | 201 apps.AppSecret, 204 |
| POST `/api/own-apps/secret` | `internal/core/apps/handlers_own_apps.go` `NewOwnSecret` | apps.NewOwnSecretInput | 200 apps.AppSecret |
| POST `/api/own-apps/remove` | `internal/core/apps/handlers_own_apps.go` `RemoveOwnApp` | apps.RemoveOwnAppInput | 204 |
| POST `/api/connected-apps/:app/remove` | `internal/core/apps/handlers_apps.go` `DisconnectApp` |  | 204 |

## base

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/docs/problems` | `internal/core/base/problem_docs.go` `ProblemPage` |  | 200 text/html |
| GET `/docs/problems/:slug` | `internal/core/base/problem_docs.go` `ProblemPage` |  | 200 text/html |

## bots

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/settings/bots` | `internal/core/bots/handlers.go` `ListBots` |  | 200 base.Page[core/bots.Bot] |
| POST `/api/settings/bots/:bot` | `internal/core/bots/handlers.go` `SetBot` | bots.SetBotInput | 204 |

## codehosts

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| POST `/api/webhooks/github` | `internal/integrations/github/intake.go` `GitHubWebhook` | application/json | 202, 204 |
| POST `/api/webhooks/code/:host/:repository` | `internal/core/codehosts/handlers_links.go` `CodeHostRepositoryWebhook` | application/json | 200, 202, 204 |
| GET `/api/v1/integrations/github/account` | `internal/integrations/github/accounts.go` `GitHubAccountStatus` |  | 200 github.GitHubAccountStatusAnswer |
| POST `/api/v1/integrations/github/account/authorize` | `internal/integrations/github/accounts.go` `StartGitHubAccount` | provider.LinkInput | 200 provider.AuthorizeAnswer |
| GET `/api/v1/integrations/github/account/callback` | `internal/integrations/github/accounts.go` `FinishGitHubAccount` | github.CallbackQuery | 303 |
| POST `/api/v1/integrations/github/account/unlink` | `internal/integrations/github/accounts.go` `UnlinkGitHubAccount` |  | 204 |
| GET `/api/v1/integrations/github/account/repositories` | `internal/integrations/github/accounts.go` `GitHubUserRepositories` | github.GitHubUserRepositoriesQuery | 200 github.GitHubUserRepositoriesAnswer |
| GET `/api/v1/integrations/github` | `internal/integrations/github/intake.go` `GitHubIntegration` |  | 200 github.GitHubIntegrationAnswer |
| POST `/api/v1/integrations/github` | `internal/integrations/github/intake.go` `SaveGitHubIntegration` | github.SaveGitHubIntegrationInput | 204 |
| POST `/api/v1/integrations/github/registration` | `internal/integrations/github/registration.go` `StartGitHubRegistration` | github.StartGitHubRegistrationInput | 200 github.GitHubRegistrationAnswer |
| GET `/api/v1/integrations/github/registration/callback` | `internal/integrations/github/registration.go` `FinishGitHubRegistration` | github.CallbackQuery | 303 |
| GET `/api/v1/integrations/github/installed-repositories` | `internal/integrations/github/installation.go` `GitHubInstallationRepositories` |  | 200 github.Page[integrations/github.GitHubRepositoryName] |
| POST `/api/v1/code-preview` | `internal/core/codehosts/handlers_preview.go` `PreviewCode` | codehosts.PreviewCodeInput | 200 codehosts.CodePreviewAnswer |
| GET `/api/v1/integrations/code-host-apps` | `internal/core/codehosts/handlers_hosts.go` `ListAppInstalls` |  | 200 base.Page[core/codehosts.AppInstall] |
| GET `/api/v1/integrations/code-host-accounts` | `internal/core/codehosts/handlers_hosts.go` `ListCodeHostAccounts` |  | 200 base.Page[core/codehosts.CodeHostLogin] |
| POST `/api/v1/integrations/code-host-accounts/:host` | `internal/core/codehosts/handlers_hosts.go` `LinkCodeHostAccount` | codehosts.TokenInput | 204 |
| POST `/api/v1/integrations/code-host-accounts/:host/remove` | `internal/core/codehosts/handlers_hosts.go` `UnlinkCodeHostAccount` |  | 204 |
| GET `/api/v1/integrations/code-hosts` | `internal/core/codehosts/handlers_hosts.go` `ListCodeHosts` |  | 200 base.Page[core/codehosts.CodeHostSettings] |
| POST `/api/v1/integrations/code-hosts` | `internal/core/codehosts/handlers_hosts.go` `AddCodeHost` | codehosts.AddCodeHostInput | 201 codehosts.AddCodeHostAnswer |
| POST `/api/v1/integrations/code-hosts/:host` | `internal/core/codehosts/handlers_hosts.go` `RenameCodeHost` | codehosts.RenameCodeHostInput | 204 |
| POST `/api/v1/integrations/code-hosts/:host/token` | `internal/core/codehosts/handlers_hosts.go` `RenewCodeHostToken` | codehosts.TokenInput | 204 |
| POST `/api/v1/integrations/code-hosts/:host/remove` | `internal/core/codehosts/handlers_hosts.go` `RemoveCodeHost` |  | 200 codehosts.RemoveCodeHostAnswer |
| POST `/api/v1/integrations/code-hosts/:host/repositories/remove` | `internal/core/codehosts/handlers_hosts.go` `RemoveCodeHostRepository` | codehosts.RemoveCodeHostRepositoryInput | 200 codehosts.RemoveCodeHostRepositoryAnswer |
| GET `/api/v1/projects/:key/repositories` | `internal/core/codehosts/handlers_project_repositories.go` `ProjectRepositories` |  | 200 codehosts.ProjectRepositoriesAnswer |
| GET `/api/v1/projects/:key/repositories/choices` | `internal/core/codehosts/handlers_project_repositories.go` `ProjectRepositoryChoices` | codehosts.RepositoryChoicesQuery | 200 base.Page[core/codehosts.RepositoryChoice] |
| POST `/api/v1/projects/:key/repositories` | `internal/core/codehosts/handlers_project_repositories.go` `AddProjectRepository` | codehosts.ProjectRepositoryInput | 204 |
| POST `/api/v1/projects/:key/repositories/linking` | `internal/core/codehosts/handlers_project_repositories.go` `SetRepositoryLinking` | codehosts.RepositoryLinkingInput | 204 |
| POST `/api/v1/projects/:key/repositories/remove` | `internal/core/codehosts/handlers_project_repositories.go` `RemoveProjectRepository` | codehosts.ProjectRepositoryInput | 200 codehosts.RemoveCodeHostRepositoryAnswer |
| GET `/api/v1/projects/:key/development` | `internal/core/codehosts/handlers_development.go` `BoardDevelopment` |  | 200 codehosts.BoardDevelopmentAnswer |
| GET `/api/v1/projects/:key/items/:item/development` | `internal/core/codehosts/handlers_development.go` `ItemDevelopment` |  | 200 codehosts.ItemDevelopmentAnswer |
| POST `/api/v1/projects/:key/items/:item/development` | `internal/core/codehosts/handlers_development.go` `LinkItemDevelopment` | codehosts.LinkItemDevelopmentInput | 204 |
| POST `/api/v1/projects/:key/items/:item/development/remove` | `internal/core/codehosts/handlers_development.go` `UnlinkItemDevelopment` | codehosts.UnlinkItemDevelopmentInput | 204 |
| POST `/api/v1/projects/:key/items/:item/development/done-when-merged` | `internal/core/codehosts/handlers_development.go` `CompleteWhenMerged` | codehosts.CompleteWhenMergedInput | 204 |

## discussions

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/discussions/channels` | `internal/core/discussions/handlers_channels.go` `ListDiscussionChannels` |  | 200 discussions.ChannelsAnswer |
| GET `/api/v1/discussions/channels/:channel` | `internal/core/discussions/handlers_channels.go` `ShowDiscussionChannel` |  | 200 discussions.ChannelDetails |
| GET `/api/v1/discussions/channels/:channel/messages` | `internal/core/discussions/handlers_channels.go` `ListDiscussionMessages` | base.Paging | 200 base.Page[core/discussions.Thread] |
| GET `/api/v1/discussions/channels/:channel/threads/:thread` | `internal/core/discussions/handlers_channels.go` `ShowDiscussionThread` |  | 200 discussions.Thread |
| GET `/api/v1/discussions/channels/:channel/files/:file` | `internal/core/discussions/handlers_files.go` `DownloadDiscussionFile` | base.FileQuery | 200 application/octet-stream, 206 application/octet-stream |
| GET `/api/v1/discussions/channels/:channel/members` | `internal/core/discussions/handlers_members.go` `ListDiscussionMembers` |  | 200 base.Page[core/discussions.Member] |
| GET `/api/v1/discussions/places` | `internal/core/discussions/handlers_channels.go` `ListDiscussionPlaces` |  | 200 base.Page[core/discussions.Place] |
| POST `/api/v1/discussions/channels` | `internal/core/discussions/handlers_channels.go` `AddDiscussionChannel` | discussions.AddChannelInput | 201 discussions.AddedChannel |
| POST `/api/v1/discussions/channels/:channel/sync` | `internal/core/discussions/handlers_channels.go` `SetDiscussionSync` | discussions.SyncInput | 204 |
| POST `/api/v1/discussions/channels/:channel/archive` | `internal/core/discussions/handlers_channels.go` `ArchiveDiscussionChannel` |  | 204 |
| POST `/api/v1/discussions/channels/:channel/members` | `internal/core/discussions/handlers_members.go` `AddDiscussionMember` | discussions.AddMemberInput | 201 |
| POST `/api/v1/discussions/channels/:channel/members/:member/remove` | `internal/core/discussions/handlers_members.go` `RemoveDiscussionMember` |  | 204 |
| GET `/api/v1/projects/:key/items/:item/discussions` | `internal/core/discussions/handlers_threads.go` `ListItemDiscussions` |  | 200 discussions.ItemDiscussions |
| POST `/api/v1/projects/:key/items/:item/discussions/restore` | `internal/core/discussions/handlers_subscriptions.go` `RestoreItemDiscussion` | discussions.RestorePlaceInput | 204 |
| GET `/api/v1/projects/:key/items/:item/subscriptions` | `internal/core/discussions/handlers_subscriptions.go` `ListItemSubscriptions` |  | 200 discussions.ItemSubscriptions |
| GET `/api/v1/projects/:key/items/:item/subscription-places` | `internal/core/discussions/handlers_subscriptions.go` `ListSubscriptionPlaces` |  | 200 discussions.SubscriptionPlaces |
| POST `/api/v1/projects/:key/items/:item/subscriptions` | `internal/core/discussions/handlers_subscriptions.go` `SubscribeItem` | discussions.SubscribeItemInput | 204 |
| POST `/api/v1/projects/:key/items/:item/subscriptions/:subscription` | `internal/core/discussions/handlers_subscriptions.go` `SetSubscriptionComments` | discussions.SubscriptionComments | 204 |
| POST `/api/v1/projects/:key/items/:item/subscriptions/:subscription/take-over` | `internal/core/discussions/handlers_subscriptions.go` `TakeOverSubscription` |  | 204 |
| POST `/api/v1/projects/:key/items/:item/subscriptions/:subscription/remove` | `internal/core/discussions/handlers_subscriptions.go` `UnsubscribeItem` |  | 204 |
| GET `/api/v1/projects/:key/items/:item/discussion-links` | `internal/core/discussions/handlers_threads.go` `ListItemDiscussionLinks` |  | 200 base.Page[core/discussions.ItemLink] |
| POST `/api/v1/projects/:key/items/:item/discussion-links/:link/remove` | `internal/core/discussions/handlers_threads.go` `RemoveItemDiscussionLink` |  | 204 |

## inbox

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/integrations/delivery` | `internal/core/notifications/handlers_delivery.go` `GetDelivery` |  | 200 notifications.GetDeliveryAnswer |
| POST `/api/v1/notifications/device` | `internal/core/notifications/handlers_delivery.go` `PushDevice` | notifications.PushDeviceInput | 204 |
| POST `/api/v1/notifications/device/test` | `internal/core/notifications/handlers_delivery.go` `TestPush` |  | 204 |
| GET `/api/v1/notifications` | `internal/core/notifications/handlers_notifications.go` `NotificationPreferences` |  | 200 notifications.NotificationPreferencesAnswer |
| PUT `/api/v1/notifications/places/:provider` | `internal/core/notifications/handlers_notifications.go` `SetNotificationPlace` | notifications.Place | 204 |
| PUT `/api/v1/notifications/places/:provider/reminders` | `internal/core/notifications/handlers_notifications.go` `SetPlaceReminders` | notifications.SetPlaceRemindersInput | 204 |
| POST `/api/v1/notifications/places/:provider/reset` | `internal/core/notifications/handlers_notifications.go` `ResetNotificationPlace` |  | 204 |
| POST `/api/v1/notifications/web` | `internal/core/notifications/handlers_notifications.go` `WebNotifications` |  | 200 base.Page[core/inbox.ItemEntryDetail] |
| PUT `/api/v1/notifications/quiet` | `internal/core/notifications/handlers_notifications.go` `SetQuietHours` | notifications.Quiet | 204 |
| POST `/api/v1/notifications/snooze` | `internal/core/notifications/handlers_notifications.go` `SnoozeNotifications` | notifications.SnoozeNotificationsInput | 204 |
| GET `/api/v1/notifications/live` | `internal/core/notifications/handlers_notifications.go` `LiveChanges` |  | 200 queries.LiveChangeSettingsRow |
| POST `/api/v1/notifications/live` | `internal/core/notifications/handlers_notifications.go` `SetLiveChanges` | notifications.SetLiveChangesInput | 204 |
| GET `/api/v1/notifications/channels` | `internal/core/notifications/handlers_delivery.go` `Channels` |  | 200 base.Page[core/notifications.ChannelInfo] |
| POST `/api/v1/integrations/delivery` | `internal/core/notifications/handlers_delivery.go` `SetDelivery` | notifications.SetDeliveryInput | 204 |
| POST `/api/v1/integrations/delivery/push` | `internal/core/notifications/handlers_delivery.go` `SetPush` | notifications.SetPushInput | 204 |
| GET `/api/v1/notifications/read/events` | `internal/core/inbox/handlers_read_stream.go` `ReadStream` |  | 200 text/event-stream |
| GET `/api/v1/inbox/entries` | `internal/core/inbox/handlers_inbox.go` `Entries` | inbox.EntriesQuery | 200 base.Page[core/inbox.Entry] |
| GET `/api/v1/inbox/unread` | `internal/core/inbox/handlers_inbox.go` `Unread` |  | 200 inbox.UnreadAnswer |
| POST `/api/v1/inbox/entries/seen` | `internal/core/inbox/handlers_inbox.go` `SetEntriesSeen` | inbox.SetEntriesSeenInput | 204 |
| POST `/api/v1/inbox/entries/read-all` | `internal/core/inbox/handlers_inbox.go` `ReadAllEntries` |  | 204 |
| GET `/api/v1/my-work` | `internal/core/inbox/handlers_inbox.go` `MyWork` |  | 200 base.Page[core/inbox/queries.MyWorkRow] |

## items

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/search` | `internal/core/items/handlers_items.go` `SearchItems` | items.SearchItemsQuery | 200 items.SearchItemsAnswer |
| GET `/api/v1/item-references` | `internal/core/items/handlers_items.go` `ItemReferences` | items.ItemReferencesQuery | 200 base.Page[core/items/queries.ItemReferencesRow] |
| POST `/api/v1/link-preview` | `internal/core/items/handlers_link_preview.go` `PreviewLink` | items.PreviewLinkInput | 200 items.PreviewLinkAnswer |
| GET `/api/v1/projects/:key/relation-items` | `internal/core/items/handlers_relations.go` `RelationItems` | items.RelationItemsQuery | 200 base.Page[core/items/queries.ExternalRelationItemsRow] |
| GET `/api/v1/projects/:key/items/:item` | `internal/core/items/handlers_details.go` `ItemDetails` |  | 200 items.ItemAnswer |
| GET `/api/v1/projects/:key/items/:item/comments` | `internal/core/items/handlers_history.go` `ItemComments` | items.PageQuery | 200 items.ItemCommentsAnswer |
| GET `/api/v1/projects/:key/items/:item/activities` | `internal/core/items/handlers_history.go` `ItemActivities` | items.ActivitiesQuery | 200 items.ItemActivitiesAnswer |
| GET `/api/v1/projects/:key/items/:item/activities/:entry` | `internal/core/items/handlers_history.go` `DescriptionChange` |  | 200 queries.DescriptionChangeRow |
| POST `/api/v1/projects/:key/items/:item/viewed` | `internal/core/items/handlers_details.go` `ViewItem` |  | 204 |
| POST `/api/v1/projects/:key/items/:item` | `internal/core/items/handlers_details.go` `EditItem` | items.EditItemInput | 204 |
| POST `/api/v1/projects/:key/items/:item/description` | `internal/core/items/handlers_details.go` `SaveDescription` | items.SaveDescriptionInput | 204 |
| POST `/api/v1/projects/:key/items/:item/fields/:field` | `internal/core/items/handlers_custom_fields.go` `SetItemField` | items.SetItemFieldInput | 204 |
| POST `/api/v1/projects/:key/items/:item/labels` | `internal/core/items/handlers_labels.go` `SetLabel` | items.SetLabelInput | 204 |
| POST `/api/v1/projects/:key/items/:item/links` | `internal/core/items/handlers_links.go` `SaveItemLink` | items.SaveItemLinkInput | 200 items.SaveItemLinkAnswer |
| POST `/api/v1/projects/:key/items/:item/links/:link/remove` | `internal/core/items/handlers_links.go` `RemoveItemLink` |  | 204 |
| POST `/api/v1/projects/:key/items/:item/attachments` | `internal/core/items/handlers_attachments.go` `UploadAttachment` | items.UploadAttachmentQuery, application/octet-stream | 201 base.Uploaded |
| GET `/api/v1/projects/:key/items/:item/attachments/:attachment` | `internal/core/items/handlers_attachments.go` `DownloadAttachment` | base.FileQuery | 200 application/octet-stream, 206 application/octet-stream |
| POST `/api/v1/projects/:key/items/:item/attachments/:attachment/remove` | `internal/core/items/handlers_attachments.go` `RemoveAttachment` |  | 204 |
| POST `/api/v1/projects/:key/items/:item/attachments/:attachment/restore` | `internal/core/items/handlers_attachments.go` `RestoreAttachment` |  | 204 |
| POST `/api/v1/projects/:key/items/:item/children` | `internal/core/items/handlers_board.go` `AddItem` | items.AddItemInput | 201 queries.AddItemRow |
| POST `/api/v1/projects/:key/items/:item/parent` | `internal/core/items/handlers_board.go` `SetItemParent` | items.SetItemParentInput | 204 |
| POST `/api/v1/projects/:key/items/:item/relations` | `internal/core/items/handlers_relations.go` `SaveRelation` | items.SaveRelationInput | 201 items.SaveRelationAnswer |
| POST `/api/v1/projects/:key/items/:item/relations/:relation` | `internal/core/items/handlers_relations.go` `SaveRelation` | items.SaveRelationInput | 200 items.SaveRelationAnswer |
| POST `/api/v1/projects/:key/items/:item/relations/:relation/remove` | `internal/core/items/handlers_relations.go` `RemoveRelation` |  | 204 |
| POST `/api/v1/projects/:key/items/:item/comments` | `internal/core/items/handlers_details.go` `Comment` | items.CommentInput | 201 |
| POST `/api/v1/projects/:key/items/:item/comments/:comment` | `internal/core/items/handlers_items.go` `ChangeComment` | items.EditCommentInput | 204 |
| POST `/api/v1/projects/:key/items/:item/comments/:comment/reactions` | `internal/core/items/handlers_reactions.go` `React` | items.ReactInput | 204 |
| POST `/api/v1/projects/:key/items/:item/comments/:comment/restore` | `internal/core/items/handlers_versions.go` `CommentChange` |  | 204 |
| POST `/api/v1/projects/:key/items/:item/comments/:comment/purge` | `internal/core/items/handlers_versions.go` `CommentChange` |  | 204 |
| GET `/api/v1/projects/:key/items/:item/versions` | `internal/core/items/handlers_versions.go` `TextVersions` | items.TextVersionsQuery | 200 items.TextVersionsAnswer |
| POST `/api/v1/projects/:key/items/:item/comments/:comment/remove` | `internal/core/items/handlers_items.go` `ChangeComment` | items.EditCommentInput | 204 |
| POST `/api/v1/projects/:key/bulk-properties` | `internal/core/items/handlers_details.go` `BulkEditProperties` | items.BulkEditPropertiesInput | 204 |
| POST `/api/v1/projects/:key/bulk-move` | `internal/core/items/handlers_board.go` `BulkMove` | items.BulkMoveInput | 204 |
| POST `/api/v1/projects/:key/items` | `internal/core/items/handlers_board.go` `AddItem` | items.AddItemInput | 201 queries.AddItemRow |
| POST `/api/v1/projects/:key/items/:item/duplicate` | `internal/core/items/handlers_triage.go` `ResolveDuplicate` | items.ResolveDuplicateInput | 204 |
| POST `/api/v1/projects/:key/items/:item/snooze` | `internal/core/items/handlers_triage.go` `SnoozeItem` | items.SnoozeItemInput | 204 |
| POST `/api/v1/projects/:key/items/:item/move` | `internal/core/items/handlers_board.go` `MoveItem` | items.MoveItemInput | 204 |
| GET `/api/v1/projects/:key/items/:item/move-options` | `internal/core/items/handlers_move.go` `MoveOptions` | items.MoveOptionsQuery | 200 items.MoveOptionsAnswer |
| POST `/api/v1/projects/:key/items/:item/move-to-project` | `internal/core/items/handlers_move.go` `MoveToProject` | items.MoveToProjectInput | 200 items.MoveToProjectAnswer |
| POST `/api/v1/projects/:key/items/:item/place` | `internal/core/items/handlers_items.go` `PlaceItem` | items.PlaceItemInput | 204 |
| POST `/api/v1/projects/:key/items/:item/assignees` | `internal/core/items/handlers_items.go` `SetItemAssignee` | items.SetItemAssigneeInput | 204 |
| POST `/api/v1/projects/:key/items/:item/watch` | `internal/core/items/handlers_items.go` `WatchItem` | items.WatchItemInput | 204 |
| POST `/api/v1/projects/:key/archive` | `internal/core/items/handlers_items.go` `ArchiveItems` | items.ArchiveItemsInput | 204 |
| POST `/api/v1/projects/:key/items/:item/planning` | `internal/core/items/handlers_planning.go` `PlanItem` | items.PlanItemInput | 204 |

## mcp

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| POST `/api/uploads/:token` | `internal/core/mcp/handlers_uploads.go` `TakeUpload` | application/octet-stream | 201 base.Uploaded |
| GET `/api/downloads/:token` | `internal/core/mcp/handlers_downloads.go` `GiveDownload` |  | 200 application/octet-stream |
| POST `/mcp` | `internal/core/mcp/handlers_mcp.go` `AnswerMCP` | mcp.RPCRequest | 200 mcp.RPCAnswer, 202, 400 mcp.RPCFailure, 413 mcp.RPCFailure |
| GET `/mcp` | `internal/core/mcp/handlers_mcp.go` `RefuseMCP` |  |  |
| DELETE `/mcp` | `internal/core/mcp/handlers_mcp.go` `RefuseMCP` |  |  |

## people

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/me/preferences` | `internal/core/people/handlers_preferences.go` `ShowPreferences` |  | 200 people.PreferencesAnswer |
| PATCH `/api/v1/me/preferences` | `internal/core/people/handlers_preferences.go` `ChangePreferences` | people.ChangePreferencesInput | 200 people.PreferencesAnswer |

## pilot

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/pilot/client.json` | `internal/core/pilot/handlers_connections.go` `DescribeKam` |  | 200 outside.ClientDocument |
| GET `/api/v1/pilot` | `internal/core/pilot/handlers_settings.go` `Status` |  | 200 pilot.StatusAnswer |
| GET `/api/v1/pilot/mentionable-people` | `internal/core/pilot/handlers_sessions.go` `MentionablePeople` |  | 200 base.Page[core/pilot/queries.PeopleRow] |
| GET `/api/v1/pilot/sessions` | `internal/core/pilot/handlers_sessions.go` `ListSessions` | pilot.ListSessionsQuery | 200 base.Page[core/pilot.SessionRow] |
| GET `/api/v1/pilot/session-status` | `internal/core/pilot/handlers_sessions.go` `SessionStatus` |  | 200 pilot.SessionStatusAnswer |
| GET `/api/v1/pilot/session-filters` | `internal/core/pilot/handlers_sessions.go` `SessionFilters` |  | 200 pilot.SessionFiltersAnswer |
| POST `/api/v1/pilot/sessions` | `internal/core/pilot/handlers_sessions.go` `NewSession` | pilot.NewSessionInput | 201 pilot.NewSessionAnswer |
| GET `/api/v1/pilot/sessions/:session` | `internal/core/pilot/handlers_sessions.go` `ShowSession` |  | 200 pilot.ShowSessionAnswer |
| POST `/api/v1/pilot/sessions/:session` | `internal/core/pilot/handlers_sessions.go` `ChangeSession` | pilot.ChangeSessionInput | 204 |
| POST `/api/v1/pilot/sessions/:session/remove` | `internal/core/pilot/handlers_sessions.go` `RemoveSession` |  | 204 |
| POST `/api/v1/pilot/sessions/:session/compact` | `internal/core/pilot/handlers_sessions.go` `CompactSession` |  | 204 |
| POST `/api/v1/pilot/sessions/:session/stop` | `internal/core/pilot/handlers_sessions.go` `StopAnswer` |  | 204 |
| GET `/api/v1/pilot/sessions/:session/subs` | `internal/core/pilot/handlers_subs.go` `ListSubSessions` |  | 200 base.Page[core/pilot.SessionFacts] |
| POST `/api/v1/pilot/sessions/:session/again` | `internal/core/pilot/handlers_subs.go` `RunSubAgain` |  | 204 |
| GET `/api/v1/pilot/repositories` | `internal/core/pilot/handlers_sessions.go` `Repositories` | pilot.RepositoriesQuery | 200 pilot.RepositoriesAnswer |
| POST `/api/v1/pilot/sessions/:session/messages` | `internal/core/pilot/handlers_sessions.go` `Ask` | pilot.AskInput | 200 pilot.SessionQuiet |
| POST `/api/v1/pilot/sessions/:session/waiting` | `internal/core/pilot/handlers_waiting.go` `WaitSession` | pilot.WaitSessionInput | 204 |
| POST `/api/v1/pilot/sessions/:session/files` | `internal/core/pilot/handlers_files.go` `AddSessionFile` | pilot.AddSessionFileQuery, application/octet-stream | 201 base.Uploaded |
| GET `/api/v1/pilot/sessions/:session/files/:file` | `internal/core/pilot/handlers_files.go` `SessionFile` | base.FileQuery | 200 application/octet-stream, 206 application/octet-stream |
| POST `/api/v1/pilot/sessions/:session/messages/:message/rating` | `internal/core/pilot/handlers_instructions.go` `RateAnswer` | pilot.RateAnswerInput | 204 |
| GET `/api/v1/pilot/sessions/:session/actions` | `internal/core/pilot/handlers_actions.go` `ListActions` |  | 200 base.Page[core/pilot.ShownAction] |
| POST `/api/v1/pilot/sessions/:session/actions` | `internal/core/pilot/handlers_actions.go` `DecideActions` | pilot.DecideActionsInput | 200 pilot.DecideActionsAnswer |
| POST `/api/v1/pilot/sessions/:session/actions/:action` | `internal/core/pilot/handlers_actions.go` `EditAction` | pilot.EditActionInput | 204 |
| GET `/api/v1/pilot/memories` | `internal/core/pilot/handlers_memories.go` `Memories` | pilot.MemoriesQuery | 200 pilot.MemoriesAnswer |
| POST `/api/v1/pilot/memories` | `internal/core/pilot/handlers_memories.go` `AddMemory` | pilot.MemoryInput | 201 pilot.MemoryAdded |
| POST `/api/v1/pilot/memories/switch` | `internal/core/pilot/handlers_memories.go` `SwitchMemory` | pilot.MemorySwitchInput | 204 |
| POST `/api/v1/pilot/memories/remove-all` | `internal/core/pilot/handlers_memories.go` `RemoveAllMemories` |  | 204 |
| POST `/api/v1/pilot/memories/:memory` | `internal/core/pilot/handlers_memories.go` `ChangeMemory` | pilot.MemoryInput | 204 |
| POST `/api/v1/pilot/memories/:memory/remove` | `internal/core/pilot/handlers_memories.go` `RemoveMemory` |  | 204 |
| GET `/api/v1/pilot/settings` | `internal/core/pilot/handlers_settings.go` `Settings` |  | 200 pilot.SettingsAnswer |
| POST `/api/v1/pilot/settings` | `internal/core/pilot/handlers_settings.go` `SaveSettings` | pilot.SaveSettingsInput | 204 |
| GET `/api/v1/pilot/settings/rules` | `internal/core/pilot/handlers_rules.go` `PilotRules` |  | 200 pilot.Rules |
| POST `/api/v1/pilot/settings/rules` | `internal/core/pilot/handlers_rules.go` `SavePilotRules` | pilot.RulesInput | 204 |
| GET `/api/v1/pilot/settings/instructions` | `internal/core/pilot/handlers_instructions.go` `Instructions` |  | 200 pilot.InstructionsAnswer |
| POST `/api/v1/pilot/settings/instructions` | `internal/core/pilot/handlers_instructions.go` `SaveInstructions` | pilot.SaveInstructionsInput | 204 |
| GET `/api/v1/pilot/settings/usage` | `internal/core/pilot/handlers_usage.go` `PilotUsage` | pilot.UsageFilter | 200 pilot.PilotUsageAnswer |
| GET `/api/v1/pilot/settings/usage/people` | `internal/core/pilot/handlers_usage.go` `PilotUsageByPerson` | pilot.UsageFilter | 200 base.Page[core/pilot/queries.RequestsByPersonRow] |
| GET `/api/v1/pilot/settings/task-models` | `internal/core/pilot/handlers_tasks.go` `TaskModels` |  | 200 pilot.TaskModelsAnswer |
| POST `/api/v1/pilot/settings/task-models/:task` | `internal/core/pilot/handlers_tasks.go` `SaveTaskModels` | pilot.SaveTaskModelsInput | 204 |
| GET `/api/v1/pilot/connections` | `internal/core/pilot/handlers_connections.go` `OwnConnections` |  | 200 base.Page[core/pilot.OwnConnection] |
| GET `/api/v1/pilot/connections/callback` | `internal/core/pilot/handlers_connections.go` `FinishConnection` | pilot.FinishConnectionQuery | 303 |
| GET `/api/v1/ai/connections/callback` | `internal/core/pilot/handlers_connections.go` `FinishConnection` | pilot.FinishConnectionQuery | 303 |
| POST `/api/v1/pilot/connections/:connection/sign-in` | `internal/core/pilot/handlers_connections.go` `StartConnection` | pilot.StartConnectionInput | 200 pilot.StartConnectionAnswer |
| POST `/api/v1/pilot/connections/:connection/sign-out` | `internal/core/pilot/handlers_connections.go` `LeaveConnection` |  | 204 |
| GET `/api/v1/pilot/settings/connections` | `internal/core/pilot/handlers_connections.go` `Connections` |  | 200 pilot.ConnectionsAnswer |
| POST `/api/v1/pilot/settings/connections` | `internal/core/pilot/handlers_connections.go` `AddConnection` | pilot.ConnectionInput | 201 pilot.AddConnectionAnswer |
| POST `/api/v1/pilot/settings/connections/:connection` | `internal/core/pilot/handlers_connections.go` `ChangeConnection` | pilot.ConnectionInput | 204 |
| POST `/api/v1/pilot/settings/connections/:connection/load` | `internal/core/pilot/handlers_connections.go` `LoadConnection` |  | 204 |
| POST `/api/v1/pilot/settings/connections/:connection/tool` | `internal/core/pilot/handlers_connections.go` `AllowConnectionTool` | pilot.AllowConnectionToolInput | 204 |
| POST `/api/v1/pilot/settings/connections/:connection/tool-roles` | `internal/core/pilot/handlers_connections_tools.go` `SetConnectionToolRoles` | pilot.SetConnectionToolRolesInput | 204 |
| GET `/api/v1/pilot/settings/connection-calls` | `internal/core/pilot/handlers_connections_tools.go` `ToolCalls` | pilot.ToolCallsQuery | 200 base.Page[core/pilot.ToolCall] |
| POST `/api/v1/pilot/settings/connections/:connection/remove` | `internal/core/pilot/handlers_connections.go` `RemoveConnection` |  | 204 |
| POST `/api/v1/projects/:key/pilot` | `internal/core/pilot/handlers_settings.go` `SetProjectSettings` | pilot.SetProjectSettingsInput | 204 |
| GET `/api/v1/projects/:key/summary` | `internal/core/pilot/handlers_summaries.go` `ProjectSummary` |  | 200 pilot.ProjectSummaryAnswer |
| POST `/api/v1/projects/:key/summary` | `internal/core/pilot/handlers_summaries.go` `RefreshProjectSummary` | pilot.SummarizeInput | 200 pilot.ProjectSummaryAnswer |
| GET `/api/v1/projects/:key/items/:item/summary` | `internal/core/pilot/handlers_summaries.go` `ItemSummary` |  | 200 pilot.ItemSummaryAnswer |
| POST `/api/v1/projects/:key/items/:item/summary` | `internal/core/pilot/handlers_summaries.go` `RefreshItemSummary` | pilot.SummarizeInput | 200 pilot.ItemSummaryAnswer |

## projects

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/projects/changes/counts` | `internal/core/projects/handlers_changes.go` `UnreadCounts` |  | 200 projects.UnreadCountsAnswer |
| GET `/api/v1/projects/:key/changes` | `internal/core/projects/handlers_changes.go` `ProjectChanges` |  | 200 projects.ProjectChangesAnswer |
| GET `/api/v1/projects/:key/changes/recent` | `internal/core/projects/handlers_changes.go` `RecentChanges` | projects.RecentChangesQuery | 200 projects.RecentChangesAnswer |
| POST `/api/v1/projects/:key/changes/seen` | `internal/core/projects/handlers_changes.go` `SeeChanges` | projects.SeeChangesInput | 204 |
| GET `/api/v1/projects/:key/events` | `internal/core/projects/handlers_live.go` `ProjectStream` |  | 200 text/event-stream |
| GET `/api/v1/projects` | `internal/core/projects/handlers_projects.go` `ListProjects` |  | 200 base.Page[core/projects/queries.ListProjectsRow] |
| POST `/api/v1/projects` | `internal/core/projects/handlers_create.go` `CreateProject` | projects.CreateProjectInput | 201 queries.CreateProjectRow |
| GET `/api/v1/projects/:key` | `internal/core/projects/handlers_projects.go` `GetProject` |  | 200 queries.ListProjectsRow |
| POST `/api/v1/projects/:key` | `internal/core/projects/handlers_projects.go` `Rename` | projects.RenameInput | 204 |
| POST `/api/v1/projects/:key/archived` | `internal/core/projects/handlers_archive.go` `Archive` | projects.ArchiveInput | 204 |
| GET `/api/v1/projects/:key/export` | `internal/core/projects/handlers_export.go` `Export` | projects.ExportQuery | 200 application/zip |
| POST `/api/v1/projects/:key/delete` | `internal/core/projects/handlers_archive.go` `Delete` | projects.DeleteInput | 204 |
| GET `/api/v1/projects/:key/members` | `internal/core/projects/handlers_projects.go` `Members` |  | 200 projects.MembersAnswer |
| POST `/api/v1/projects/:key/members` | `internal/core/projects/handlers_projects.go` `SetMember` | projects.SetMemberInput | 204 |
| POST `/api/v1/projects/:key/members/remove` | `internal/core/projects/handlers_projects.go` `RemoveMember` | projects.RemoveMemberInput | 204 |
| GET `/api/v1/projects/:key/imports` | `internal/core/imports/handlers.go` `ListImports` |  | 200 imports.ListImportsAnswer |
| POST `/api/v1/projects/:key/imports` | `internal/core/imports/handlers.go` `StartImport` | imports.Request | 202 imports.StartImportAnswer |
| POST `/api/v1/projects/:key/imports/:id/choices` | `internal/core/imports/handlers.go` `SaveChoices` | imports.Choices | 204 |
| POST `/api/v1/projects/:key/imports/:id/suggest` | `internal/core/imports/handlers.go` `SuggestMatches` |  | 200 imports.Suggestions |
| POST `/api/v1/projects/:key/imports/:id/confirm` | `internal/core/imports/handlers.go` `ConfirmImport` | imports.Choices | 204 |
| POST `/api/v1/projects/:key/imports/:id/stop` | `internal/core/imports/handlers.go` `StopImport` |  | 204 |
| GET `/api/v1/icons` | `internal/core/board/handlers_customize.go` `Icons` |  | 200 board.IconsAnswer |
| GET `/api/v1/projects/:key/board` | `internal/core/board/handlers_board.go` `Board` | board.BoardQuery | 200 board.BoardAnswer |
| GET `/api/v1/projects/:key/states/:id/items` | `internal/core/board/handlers_board.go` `StateItems` |  | 200 board.StateItemsAnswer |
| POST `/api/v1/projects/:key/blocked-rule` | `internal/core/board/handlers_blocked_work.go` `SetBlockedRule` | board.SetBlockedRuleInput | 204 |
| POST `/api/v1/projects/:key/fields` | `internal/core/board/handlers_fields.go` `SaveField` | board.SaveFieldInput | 201 board.SaveFieldAnswer |
| POST `/api/v1/projects/:key/fields/:id` | `internal/core/board/handlers_fields.go` `SaveField` | board.SaveFieldInput | 200 board.SaveFieldAnswer |
| POST `/api/v1/projects/:key/views` | `internal/core/board/handlers_views.go` `CreateView` | board.ViewInput | 200 board.SaveViewAnswer |
| PUT `/api/v1/projects/:key/views/:id` | `internal/core/board/handlers_views.go` `UpdateView` | board.ViewInput | 204 |
| POST `/api/v1/projects/:key/views/:id/remove` | `internal/core/board/handlers_views.go` `DeleteView` |  | 204 |
| PUT `/api/v1/projects/:key/views/chosen` | `internal/core/board/handlers_views.go` `ChooseView` | board.ChooseViewInput | 204 |
| POST `/api/v1/projects/:key/states/:id` | `internal/core/board/handlers_views.go` `EditWorkflow` | board.EditWorkflowInput | 204 |
| POST `/api/v1/projects/:key/states/:id/remove` | `internal/core/board/handlers_views.go` `EditWorkflow` | board.EditWorkflowInput | 204 |
| POST `/api/v1/projects/:key/labels/:id` | `internal/core/board/handlers_views.go` `EditWorkflow` | board.EditWorkflowInput | 204 |
| POST `/api/v1/projects/:key/labels/:id/remove` | `internal/core/board/handlers_views.go` `EditWorkflow` | board.EditWorkflowInput | 204 |
| POST `/api/v1/projects/:key/states` | `internal/core/board/handlers_customize.go` `CreateState` | board.CreateStateInput | 201 board.CreateStateAnswer |
| POST `/api/v1/projects/:key/labels` | `internal/core/board/handlers_customize.go` `CreateLabel` | board.CreateLabelInput | 201 board.CreateLabelAnswer |
| POST `/api/v1/projects/:key/labels/restore` | `internal/core/board/handlers_customize.go` `RestoreLabels` |  | 200 board.RestoreLabelsAnswer |
| POST `/api/v1/projects/:key/templates` | `internal/core/board/handlers_templates.go` `SaveTemplate` | board.SaveTemplateInput | 201 board.CreateTemplateAnswer |
| POST `/api/v1/projects/:key/templates/:id` | `internal/core/board/handlers_templates.go` `SaveTemplate` | board.SaveTemplateInput | 204 |
| POST `/api/v1/projects/:key/templates/:id/remove` | `internal/core/board/handlers_templates.go` `DeleteTemplate` |  | 204 |
| POST `/api/v1/projects/:key/cycles` | `internal/core/board/handlers_cycles.go` `SaveCycle` | board.SaveCycleInput | 201 board.SaveCycleAnswer, 204 |
| POST `/api/v1/projects/:key/cycles/:cycle` | `internal/core/board/handlers_cycles.go` `SaveCycle` | board.SaveCycleInput | 201 board.SaveCycleAnswer, 204 |
| POST `/api/v1/projects/:key/cycles/:cycle/remove` | `internal/core/board/handlers_modules.go` `DeletePlan` |  | 204 |
| POST `/api/v1/projects/:key/cycle-items` | `internal/core/board/handlers_cycles.go` `MoveCycleItems` | board.MoveCycleItemsInput | 204 |
| POST `/api/v1/projects/:key/modules` | `internal/core/board/handlers_modules.go` `SaveModule` | board.SaveModuleInput | 201 board.SaveModuleAnswer, 204 |
| POST `/api/v1/projects/:key/modules/:module` | `internal/core/board/handlers_modules.go` `SaveModule` | board.SaveModuleInput | 201 board.SaveModuleAnswer, 204 |
| POST `/api/v1/projects/:key/modules/:module/remove` | `internal/core/board/handlers_modules.go` `DeletePlan` |  | 204 |
| POST `/api/v1/projects/:key/modules/:module/items` | `internal/core/board/handlers_modules.go` `SetModuleItems` | board.SetModuleItemsInput | 204 |

## reminders

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/reminders` | `internal/core/reminders/handlers.go` `ListReminders` | reminders.ListQuery | 200 base.Page[core/reminders.Reminder] |
| POST `/api/v1/reminders` | `internal/core/reminders/handlers.go` `AddReminder` | reminders.ReminderInput | 201 reminders.Reminder |
| GET `/api/v1/reminders/channels` | `internal/core/reminders/handlers.go` `ReminderChannels` |  | 200 base.Page[core/reminders.Channel] |
| POST `/api/v1/reminders/runs/:run/snooze` | `internal/core/reminders/handlers.go` `SnoozeRun` | reminders.SnoozeInput | 200 reminders.Snoozed |
| POST `/api/v1/reminders/preview` | `internal/core/reminders/handlers.go` `PreviewReminder` | reminders.PreviewInput | 200 reminders.Preview |
| GET `/api/v1/reminders/:reminder` | `internal/core/reminders/handlers.go` `ShowReminder` |  | 200 reminders.Reminder |
| POST `/api/v1/reminders/:reminder` | `internal/core/reminders/handlers.go` `ChangeReminder` | reminders.ReminderChange | 200 reminders.Reminder |
| POST `/api/v1/reminders/:reminder/remove` | `internal/core/reminders/handlers.go` `RemoveReminder` |  | 200 reminders.Reminder |
| POST `/api/v1/reminders/:reminder/restore` | `internal/core/reminders/handlers.go` `RestoreReminder` |  | 200 reminders.Reminder |
| POST `/api/v1/reminders/:reminder/run` | `internal/core/reminders/handlers.go` `RunReminder` |  | 200 reminders.Reminder |
| GET `/api/v1/reminders/:reminder/runs` | `internal/core/reminders/handlers.go` `ReminderRuns` | reminders.RunsQuery | 200 base.Page[core/reminders.Run] |

## settings

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/health` | `internal/core/settings/handlers_background_work.go` `Health` |  | 204 |
| GET `/api/ready` | `internal/core/settings/handlers_background_work.go` `Ready` |  | 204 |
| GET `/api/restore-status` | `internal/core/backups/handlers_backups.go` `RestoreStatus` |  | 200 backups.Progress |
| GET `/icon-512.png` | `internal/core/settings/handlers_logo.go` `Icon` |  | 200 image/png, 304 |
| GET `/icon-192.png` | `internal/core/settings/handlers_logo.go` `Icon` |  | 200 image/png, 304 |
| GET `/icon-maskable-512.png` | `internal/core/settings/handlers_logo.go` `Icon` |  | 200 image/png, 304 |
| GET `/apple-touch-icon.png` | `internal/core/settings/handlers_logo.go` `Icon` |  | 200 image/png, 304 |
| GET `/favicon.ico` | `internal/core/settings/handlers_logo.go` `Icon` |  | 200 image/x-icon, 304 |
| GET `/api/settings/roles` | `internal/core/people/handlers_roles.go` `ListRoles` |  | 200 base.Page[core/people/queries.RolesRow] |
| GET `/api/settings/people` | `internal/core/people/handlers_people.go` `ListPeople` |  | 200 base.Page[core/people.ListedPerson] |
| POST `/api/settings/people` | `internal/core/people/handlers_people.go` `AddPerson` | people.AddPersonInput | 201 people.AddPersonAnswer |
| POST `/api/settings/people/:person` | `internal/core/people/handlers_people.go` `ChangePerson` | base.PersonInput | 204 |
| POST `/api/settings/people/:person/password-link` | `internal/core/people/handlers_people.go` `PersonPasswordLink` |  | 200 people.PasswordLinkAnswer |
| POST `/api/settings/people/:person/password-link/email` | `internal/core/people/handlers_people.go` `EmailPasswordLink` |  | 204 |
| POST `/api/settings/people/:person/password-allowed` | `internal/core/people/handlers_people.go` `AllowPassword` | people.AllowPasswordInput | 204 |
| POST `/api/settings/people/:person/sign-out` | `internal/core/people/handlers_people.go` `SignOutPerson` |  | 204 |
| GET `/api/settings/people/:person/sessions` | `internal/core/people/handlers_people.go` `PersonSessions` |  | 200 base.Page[core/accounts.Session] |
| POST `/api/settings/people/:person/sessions/:session/remove` | `internal/core/people/handlers_people.go` `EndPersonSession` |  | 204 |
| POST `/api/settings/people/:person/two-step-off` | `internal/core/people/handlers_people.go` `ResetTwoStep` |  | 204 |
| POST `/api/settings/people/:person/providers/:provider/remove` | `internal/core/people/handlers_people.go` `UnlinkPersonProvider` |  | 204 |
| POST `/api/settings/people/:person/role` | `internal/core/people/handlers_people.go` `SetPersonRole` | people.SetPersonRoleInput | 204 |
| POST `/api/settings/people/:person/deactivate` | `internal/core/people/handlers_people.go` `DeactivatePerson` | people.DeactivatePersonInput | 200 people.DeactivatePersonAnswer |
| POST `/api/settings/people/:person/activate` | `internal/core/people/handlers_people.go` `ActivatePerson` |  | 204 |
| POST `/api/settings/people/:person/delete` | `internal/core/people/handlers_people.go` `DeletePerson` |  | 204 |
| POST `/api/settings/people/:person/anonymize` | `internal/core/people/handlers_people.go` `AnonymizePerson` |  | 204 |
| POST `/api/settings/roles` | `internal/core/people/handlers_roles.go` `SaveRole` | people.SaveRoleInput | 200 people.SaveRoleAnswer |
| POST `/api/settings/roles/remove` | `internal/core/people/handlers_roles.go` `RemoveRole` | people.RemoveRoleInput | 204 |
| GET `/api/settings/integration-errors` | `internal/core/settings/handlers_integration_errors.go` `IntegrationErrors` |  | 200 base.Page[core/settings.IntegrationError] |
| POST `/api/settings/integration-errors/clear` | `internal/core/settings/handlers_integration_errors.go` `ClearIntegrationError` | settings.ClearIntegrationErrorInput | 204 |
| GET `/api/settings/email` | `internal/core/settings/handlers_email.go` `ShowEmail` |  | 200 settings.ShowEmailAnswer |
| POST `/api/settings/email` | `internal/core/settings/handlers_email.go` `SaveEmail` | settings.SaveEmailInput | 204 |
| POST `/api/settings/email/remove` | `internal/core/settings/handlers_email.go` `RemoveEmail` | settings.RemoveEmailInput | 204 |
| POST `/api/settings/email/test` | `internal/core/settings/handlers_email.go` `TestEmail` | settings.TestEmailInput | 204 |
| GET `/api/settings/history` | `internal/core/settings/handlers_providers.go` `ShowHistory` |  | 200 base.Page[core/settings/queries.InstanceHistoryRow] |
| GET `/api/settings/providers` | `internal/core/settings/handlers_providers.go` `ListProviders` |  | 200 settings.ListProvidersAnswer |
| POST `/api/settings/providers` | `internal/core/settings/handlers_providers.go` `SaveProvider` | settings.SaveProviderInput | 201 settings.SaveProviderAnswer |
| POST `/api/settings/providers/:provider` | `internal/core/settings/handlers_providers.go` `SaveProvider` | settings.SaveProviderInput | 200 settings.SaveProviderAnswer |
| POST `/api/settings/providers/:provider/test` | `internal/core/settings/handlers_providers.go` `TestProvider` |  | 204 |
| POST `/api/settings/providers/:provider/remove` | `internal/core/settings/handlers_providers.go` `RemoveProvider` |  | 204 |
| GET `/api/settings/rules` | `internal/core/settings/handlers_providers.go` `ShowRules` |  | 200 settings.ShowRulesAnswer |
| POST `/api/settings/rules` | `internal/core/settings/handlers_providers.go` `SaveRules` | settings.SaveRulesInput | 204 |
| GET `/api/settings/external-apps` | `internal/core/settings/handlers_external_apps.go` `ShowExternalApps` |  | 200 settings.ExternalApps |
| POST `/api/settings/external-apps` | `internal/core/settings/handlers_external_apps.go` `SaveExternalApps` | settings.SaveExternalAppsInput | 204 |
| POST `/api/settings/name` | `internal/core/settings/handlers_providers.go` `RenameKam` | settings.RenameKamInput | 204 |
| POST `/api/settings/logo` | `internal/core/settings/handlers_logo.go` `UploadLogo` | image/png | 204 |
| POST `/api/settings/logo/remove` | `internal/core/settings/handlers_logo.go` `RemoveLogo` |  | 204 |
| POST `/api/settings/brand-color` | `internal/core/settings/handlers_features.go` `SetBrandColor` | settings.SetBrandColorInput | 204 |
| GET `/api/settings/features` | `internal/core/settings/handlers_features.go` `ShowFeatures` |  | 200 settings.Features |
| GET `/api/settings/project-presets` | `internal/core/settings/handlers_features.go` `ShowProjectPresets` |  | 200 projects.ProjectDefaults |
| PATCH `/api/settings/features` | `internal/core/settings/handlers_features.go` `SaveFeatures` | settings.SaveFeaturesInput | 200 settings.Features |
| GET `/api/settings/defaults` | `internal/core/settings/handlers_features.go` `ShowDefaults` |  | 200 settings.Defaults |
| PATCH `/api/settings/defaults` | `internal/core/settings/handlers_features.go` `SaveDefaults` | settings.SaveDefaultsInput | 200 settings.Defaults |
| GET `/api/settings/background-work` | `internal/core/settings/handlers_background_work.go` `BackgroundWork` |  | 200 base.Page[core/settings/queries.BackgroundWork] |
| POST `/api/settings/background-work/clear` | `internal/core/settings/handlers_background_work.go` `ClearWorkError` | settings.ClearWorkErrorInput | 204 |
| GET `/api/settings/onboarding` | `internal/core/settings/handlers_onboarding.go` `ShowOnboarding` |  | 200 settings.ShowOnboardingAnswer |
| POST `/api/settings/onboarding` | `internal/core/settings/handlers_onboarding.go` `SetOnboarding` | settings.SetOnboardingInput | 204 |
| GET `/api/settings/releases` | `internal/core/settings/handlers_releases.go` `ShowReleases` | settings.ReleasesQuery | 200 settings.ReleasesAnswer |
| GET `/api/settings/notices` | `internal/core/settings/handlers_notices.go` `AdminNotices` |  | 200 base.Page[core/settings/queries.AdminNoticesRow] |
| POST `/api/settings/notices/dismiss` | `internal/core/settings/handlers_notices.go` `DismissAdminNotice` | settings.DismissAdminNoticeInput | 204 |
| GET `/api/settings/machines` | `internal/core/settings/handlers_apps.go` `ListMachines` |  | 200 base.Page[core/settings/queries.MachinesRow] |
| POST `/api/settings/machines` | `internal/core/settings/handlers_apps.go` `SaveMachine` | settings.SaveMachineInput | 201 settings.MachineKey, 204 |
| POST `/api/settings/machines/key` | `internal/core/settings/handlers_apps.go` `NewMachineKey` | settings.NewMachineKeyInput | 200 settings.MachineKey |
| POST `/api/settings/machines/key/remove` | `internal/core/settings/handlers_apps.go` `RemoveMachineKey` | settings.MachineInput | 204 |
| POST `/api/settings/machines/remove` | `internal/core/settings/handlers_apps.go` `RemoveMachine` | settings.MachineInput | 204 |
| GET `/api/settings/backups` | `internal/core/backups/handlers_backups.go` `ShowBackups` |  | 200 backups.ShowBackupsAnswer |
| POST `/api/settings/backups` | `internal/core/backups/handlers_backups.go` `SaveBackups` | backups.SettingsInput | 204 |
| POST `/api/settings/backups/test` | `internal/core/backups/handlers_backups.go` `TestBackupStorage` | backups.TestBackupStorageInput | 204 |
| POST `/api/settings/backups/run` | `internal/core/backups/handlers_backups.go` `BackUpNow` | backups.BackUpNowInput | 204 |
| GET `/api/settings/backups/list` | `internal/core/backups/handlers_backups.go` `ListBackups` |  | 200 base.Page[core/backups.Backup] |
| POST `/api/settings/backups/check` | `internal/core/backups/handlers_backups.go` `CheckRestore` | backups.RestoreInput | 200 backups.CheckRestoreAnswer |
| POST `/api/settings/backups/restore` | `internal/core/backups/handlers_backups.go` `Restore` | backups.RestoreInput | 202 |
| GET `/api/settings/sign-in-paused` | `internal/core/backups/handlers_backups.go` `PausedSignIn` |  | 200 base.Page[core/backups/queries.PausedSignInRow] |
| POST `/api/settings/sign-in-paused/resume` | `internal/core/backups/handlers_backups.go` `ResumeSignIn` | backups.ResumeSignInInput | 204 |
| GET `/api/v1/integrations` | `internal/core/settings/handlers_integrations.go` `ListIntegrations` |  | 200 base.Page[core/settings.Integration] |
| GET `/api/v1/marked-accounts` | `internal/core/people/handlers_roles.go` `MarkedAccounts` |  | 200 base.Page[core/people/queries.MarkedAccountsRow] |

## slack

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| POST `/api/webhooks/slack/commands` | `internal/integrations/slack/bot_command_hook.go` `Command` | application/x-www-form-urlencoded | 200 application/json |
| POST `/api/webhooks/slack/interactions` | `internal/integrations/slack/interaction.go` `Interaction` | application/x-www-form-urlencoded | 200 application/json |
| POST `/api/webhooks/slack/events` | `internal/integrations/slack/events_hook.go` `Events` | application/json | 200 application/json |
| GET `/api/v1/integrations/slack/account` | `internal/integrations/slack/app_accounts.go` `AccountStatus` |  | 200 slack.AccountStatusAnswer |
| POST `/api/v1/integrations/slack/account/challenge` | `internal/integrations/slack/app_accounts.go` `StartAccountLink` | slack.StartAccountLinkInput | 204 |
| POST `/api/v1/integrations/slack/account/confirm` | `internal/integrations/slack/app_accounts.go` `ConfirmAccountLink` | slack.ConfirmAccountLinkInput | 204 |
| POST `/api/v1/integrations/slack/account/authorize` | `internal/integrations/slack/app_sign_in.go` `StartSignIn` | slack.StartSignInInput | 200 provider.AuthorizeAnswer |
| GET `/api/v1/integrations/slack/account/callback` | `internal/integrations/slack/app_sign_in.go` `FinishSignIn` | slack.FinishSignInQuery | 303 |
| POST `/api/v1/integrations/slack/account/notifications` | `internal/integrations/slack/notify_settings.go` `SetNotifications` | slack.SetNotificationsInput | 204 |
| POST `/api/v1/integrations/slack/account/notifications/test` | `internal/integrations/slack/notify_settings.go` `TestNotification` |  | 204 |
| POST `/api/v1/integrations/slack/account/unlink` | `internal/integrations/slack/app_accounts.go` `UnlinkAccount` |  | 204 |
| GET `/api/v1/integrations/slack` | `internal/integrations/slack/app_workspace.go` `WorkspaceStatus` |  | 200 slack.WorkspaceStatusAnswer |
| POST `/api/v1/integrations/slack` | `internal/integrations/slack/app_workspace.go` `ConnectWorkspace` | slack.ConnectWorkspaceInput | 204 |
| POST `/api/v1/integrations/slack/verify` | `internal/integrations/slack/app_workspace.go` `VerifyWorkspace` |  | 204 |
| POST `/api/v1/integrations/slack/name` | `internal/integrations/slack/app_manifest_update.go` `SetAppName` | slack.SetAppNameInput | 200 slack.AppNameAnswer |
| POST `/api/v1/integrations/slack/update-app` | `internal/integrations/slack/app_manifest_update.go` `UpdateApp` |  | 200 slack.ManifestUpdateResult |
| GET `/api/v1/integrations/slack/app-icon` | `internal/integrations/slack/app_icon.go` `AppIcon` |  | 200 image/png |
| POST `/api/v1/integrations/slack/app-icon/upload` | `internal/integrations/slack/app_icon.go` `UploadAppIcon` | image/png | 204 |
| POST `/api/v1/integrations/slack/app-icon` | `internal/integrations/slack/app_icon.go` `SetAppIcon` |  | 204 |
| GET `/api/v1/integrations/slack/app-settings` | `internal/integrations/slack/app_icon.go` `OpenAppSettings` |  | 303 |
| POST `/api/v1/integrations/slack/app` | `internal/integrations/slack/app.go` `ConnectApp` | slack.ConnectAppInput | 204 |
| POST `/api/v1/integrations/slack/app/remove` | `internal/integrations/slack/app.go` `DisconnectApp` |  | 204 |
| POST `/api/v1/integrations/slack/app/credentials` | `internal/integrations/slack/app.go` `SaveAppCredentials` | slack.SaveAppCredentialsInput | 204 |
| POST `/api/v1/integrations/slack/app/discard` | `internal/integrations/slack/app.go` `DiscardApp` |  | 204 |
| POST `/api/v1/integrations/slack/install` | `internal/integrations/slack/app.go` `StartInstall` |  | 200 provider.AuthorizeAnswer |
| POST `/api/v1/integrations/slack/sign-in` | `internal/integrations/slack/app_sign_in.go` `ConfigureSignIn` | slack.ConfigureSignInInput | 204 |
| POST `/api/v1/integrations/slack/commands` | `internal/integrations/slack/app_commands.go` `ConfigureCommands` | slack.ConfigureCommandsInput | 204 |
| POST `/api/v1/integrations/slack/disconnect` | `internal/integrations/slack/app_workspace_kept.go` `DisconnectWorkspace` |  | 204 |
| POST `/api/v1/integrations/slack/remove` | `internal/integrations/slack/app_workspace_kept.go` `RemoveWorkspace` |  | 204 |
| POST `/api/v1/integrations/slack/replace` | `internal/integrations/slack/app_workspace_kept.go` `ReplaceWorkspace` | slack.ReplaceWorkspaceInput | 204 |
| GET `/api/v1/projects/:key/items/:item/slack-messages` | `internal/integrations/slack/discussion_item_threads.go` `ListCommentMessages` |  | 200 slack.Page[integrations/slack.CommentMessage] |
| POST `/api/v1/projects/:key/items/:item/slack-threads/:thread/share` | `internal/integrations/slack/discussion_thread_links.go` `ShareComment` | slack.ShareCommentInput | 204 |

## spec

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/openapi.json` | `internal/core/spec` `Serve` |  | 200 application/json |

## webhooks

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/webhooks` | `internal/core/webhooks/handlers_webhooks.go` `ListWebhooks` |  | 200 base.Page[core/webhooks.Webhook] |
| POST `/api/v1/webhooks` | `internal/core/webhooks/handlers_webhooks.go` `AddWebhook` | webhooks.WebhookChange | 201 webhooks.WebhookSecret |
| GET `/api/v1/webhooks/:webhook` | `internal/core/webhooks/handlers_webhooks.go` `GetWebhook` |  | 200 webhooks.Webhook |
| POST `/api/v1/webhooks/:webhook` | `internal/core/webhooks/handlers_webhooks.go` `ChangeWebhook` | webhooks.WebhookChange | 204 |
| POST `/api/v1/webhooks/:webhook/stop` | `internal/core/webhooks/handlers_webhooks.go` `StopWebhook` |  | 204 |
| POST `/api/v1/webhooks/:webhook/remove` | `internal/core/webhooks/handlers_webhooks.go` `RemoveWebhook` |  | 204 |
| POST `/api/v1/webhooks/:webhook/secret` | `internal/core/webhooks/handlers_webhooks.go` `RenewWebhookSecret` |  | 200 webhooks.WebhookSecret |
| POST `/api/v1/webhooks/:webhook/test` | `internal/core/webhooks/handlers_webhooks.go` `TestWebhook` |  | 204 |
| GET `/api/v1/webhooks/:webhook/deliveries` | `internal/core/webhooks/handlers_webhooks.go` `WebhookDeliveries` | base.Paging | 200 base.Page[core/webhooks.Delivery] |
| POST `/api/v1/webhooks/:webhook/deliveries/:delivery` | `internal/core/webhooks/handlers_webhooks.go` `RepeatWebhookDelivery` |  | 204 |

## wiki

| Route | Handler | Reads | Answers |
| --- | --- | --- | --- |
| GET `/api/v1/wiki` | `internal/core/wiki/handlers_wiki.go` `WikiIndex` |  | 200 wiki.WikiIndexAnswer |
| GET `/api/v1/wiki/:page` | `internal/core/wiki/handlers_wiki.go` `WikiPage` |  | 200 wiki.WikiPageAnswer |
| POST `/api/v1/wiki` | `internal/core/wiki/handlers_wiki.go` `SaveWikiPage` | wiki.SaveWikiPageInput | 201 wiki.SaveWikiPageAnswer |
| POST `/api/v1/wiki/:page` | `internal/core/wiki/handlers_wiki.go` `SaveWikiPage` | wiki.SaveWikiPageInput | 200 wiki.SaveWikiPageAnswer |
| POST `/api/v1/wiki/:page/delete` | `internal/core/wiki/handlers_wiki.go` `DeleteWikiPage` |  | 204 |
| POST `/api/v1/wiki/:page/restore` | `internal/core/wiki/handlers_wiki.go` `RestoreWikiPage` |  | 204 |
| POST `/api/v1/wiki/:page/move` | `internal/core/wiki/handlers_wiki.go` `MoveWikiPage` | wiki.MoveWikiPageInput | 204 |
| GET `/api/v1/wiki/:page/versions` | `internal/core/wiki/handlers_live.go` `WikiVersions` | base.Paging | 200 base.Page[core/wiki/queries.WikiVersionsRow] |
| GET `/api/v1/wiki/:page/versions/:revision` | `internal/core/wiki/handlers_live.go` `WikiVersion` |  | 200 queries.WikiVersionRow |
| POST `/api/v1/wiki/:page/draft` | `internal/core/wiki/handlers_live.go` `SyncWikiDraft` | wiki.SyncWikiDraftInput | 200 wiki.DraftState, 204 |
| POST `/api/v1/wiki/:page/draft/discard` | `internal/core/wiki/handlers_live.go` `DiscardWikiDraft` | wiki.DiscardWikiDraftInput | 204 |
| GET `/api/v1/wiki/:page/draft/events` | `internal/core/wiki/handlers_live.go` `WikiStream` |  | 200 text/event-stream |
| GET `/api/v1/wiki/:page/files` | `internal/core/wiki/handlers_text_files.go` `ListWikiFiles` |  | 200 base.Page[core/wiki/queries.ListWikiFilesRow] |
| POST `/api/v1/wiki-files/attachments` | `internal/core/wiki/handlers_text_files.go` `UploadWikiFile` | wiki.UploadWikiFileQuery, application/octet-stream | 201 base.Uploaded |
| POST `/api/v1/wiki-files/attachments/:file/remove` | `internal/core/wiki/handlers_text_files.go` `RemoveWikiFile` |  | 204 |
| POST `/api/v1/files` | `internal/core/wiki/handlers_text_files.go` `UploadFileDraft` | wiki.UploadFileDraftQuery, application/octet-stream | 201 base.Uploaded |
| POST `/api/v1/files/check` | `internal/core/wiki/handlers_text_files.go` `CheckTextFiles` | wiki.CheckTextFilesInput | 200 wiki.CheckTextFilesAnswer |
| GET `/api/v1/files` | `internal/core/wiki/handlers_text_files.go` `TextFiles` | base.IDsQuery | 200 base.Page[core/wiki/queries.TextFilesRow] |
| GET `/api/v1/files/:file` | `internal/core/wiki/handlers_text_files.go` `TextFile` | base.FileQuery | 200 application/octet-stream, 206 application/octet-stream |
