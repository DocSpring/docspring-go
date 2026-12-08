# UpdateAccountSlackNotificationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TemplateIds** | Pointer to **[]string** | For an account Slack notification: the IDs of the templates it posts for. With `folder_ids`, it posts for a template that either list includes. Both empty posts for every template. Always empty for a template's own Slack notification. | [optional] 
**FolderIds** | Pointer to **[]string** | For an account Slack notification: the IDs of folders whose templates it posts for, including the templates in the folders inside them. Always empty for a template's own Slack notification. | [optional] 
**Name** | Pointer to **NullableString** | A name for the Slack notification, shown in the dashboard. Null shows its channel instead. | [optional] 
**Enabled** | Pointer to **bool** | Whether it posts messages. DocSpring turns a Slack notification off after 3 days of failed messages, or straight away when Slack says its webhook no longer works, such as when the channel was archived or the webhook removed. | [optional] 
**WebhookUrl** | Pointer to **string** | The webhook URL that messages are posted to: a Slack incoming webhook URL, or any public http or https URL that takes Slack's messages, such as a Mattermost incoming webhook or a Discord webhook URL that ends in `/slack`. Anyone who has the URL can post to the channel, so it's never returned. Sending another URL makes the notification post there instead, and `channel` becomes null. | [optional] 
**Events** | Pointer to [**[]SlackNotificationEvent**](SlackNotificationEvent.md) | The events it posts a message for. Each one is posted when a webhook for the same event would be sent. A new Slack notification posts for `submission.processed` only. | [optional] 
**Messages** | Pointer to **map[string]string** | Your own message for any of the events, by event name, such as `{"submission.failed": "{{ template.name }} failed: {{ submission.error }}"}`. An event without one posts its default message. Each message is a Liquid template with the variables `account.name`, `template.name`, `template.id`, `template.url`, `submission.id`, `submission.url`, `submission.document` ("PDF" or "Word document"), `submission.error` (why a submission failed), `event.name`, the submission's values as `data.&lt;field name&gt;` (`data["field name"]` for a name with spaces) and its metadata as `metadata.&lt;key&gt;`. A signature request's events also have `signer.name`, `signer.email` and `signer.description`, such as "Ada Lovelace (ada@example.com)". The text is Slack's mrkdwn, so it can use `*bold*` and `&lt;url|text&gt;` links. Every value a variable prints is escaped, so it shows as text and never as a mention or a link. Sending `messages` replaces all of them. | [optional] 
**IncludeLinks** | Pointer to **bool** | Whether each message has links under it to the submission in the dashboard, and to its files once they're generated. True for a new Slack notification. | [optional] 
**SubmissionType** | Pointer to [**SlackNotificationSubmissionType**](SlackNotificationSubmissionType.md) | Which submissions post messages: `live`, `test` or `all`. A new Slack notification posts for `live` submissions. | [optional] 
**FailureNotificationsEnabled** | Pointer to **bool** | Whether the account's owner gets an email when the Slack notification's messages keep failing. | [optional] 

## Methods

### NewUpdateAccountSlackNotificationRequest

`func NewUpdateAccountSlackNotificationRequest() *UpdateAccountSlackNotificationRequest`

NewUpdateAccountSlackNotificationRequest instantiates a new UpdateAccountSlackNotificationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateAccountSlackNotificationRequestWithDefaults

`func NewUpdateAccountSlackNotificationRequestWithDefaults() *UpdateAccountSlackNotificationRequest`

NewUpdateAccountSlackNotificationRequestWithDefaults instantiates a new UpdateAccountSlackNotificationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTemplateIds

`func (o *UpdateAccountSlackNotificationRequest) GetTemplateIds() []string`

GetTemplateIds returns the TemplateIds field if non-nil, zero value otherwise.

### GetTemplateIdsOk

`func (o *UpdateAccountSlackNotificationRequest) GetTemplateIdsOk() (*[]string, bool)`

GetTemplateIdsOk returns a tuple with the TemplateIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateIds

`func (o *UpdateAccountSlackNotificationRequest) SetTemplateIds(v []string)`

SetTemplateIds sets TemplateIds field to given value.

### HasTemplateIds

`func (o *UpdateAccountSlackNotificationRequest) HasTemplateIds() bool`

HasTemplateIds returns a boolean if a field has been set.

### GetFolderIds

`func (o *UpdateAccountSlackNotificationRequest) GetFolderIds() []string`

GetFolderIds returns the FolderIds field if non-nil, zero value otherwise.

### GetFolderIdsOk

`func (o *UpdateAccountSlackNotificationRequest) GetFolderIdsOk() (*[]string, bool)`

GetFolderIdsOk returns a tuple with the FolderIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFolderIds

`func (o *UpdateAccountSlackNotificationRequest) SetFolderIds(v []string)`

SetFolderIds sets FolderIds field to given value.

### HasFolderIds

`func (o *UpdateAccountSlackNotificationRequest) HasFolderIds() bool`

HasFolderIds returns a boolean if a field has been set.

### GetName

`func (o *UpdateAccountSlackNotificationRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateAccountSlackNotificationRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateAccountSlackNotificationRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateAccountSlackNotificationRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *UpdateAccountSlackNotificationRequest) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *UpdateAccountSlackNotificationRequest) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetEnabled

`func (o *UpdateAccountSlackNotificationRequest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UpdateAccountSlackNotificationRequest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UpdateAccountSlackNotificationRequest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UpdateAccountSlackNotificationRequest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetWebhookUrl

`func (o *UpdateAccountSlackNotificationRequest) GetWebhookUrl() string`

GetWebhookUrl returns the WebhookUrl field if non-nil, zero value otherwise.

### GetWebhookUrlOk

`func (o *UpdateAccountSlackNotificationRequest) GetWebhookUrlOk() (*string, bool)`

GetWebhookUrlOk returns a tuple with the WebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookUrl

`func (o *UpdateAccountSlackNotificationRequest) SetWebhookUrl(v string)`

SetWebhookUrl sets WebhookUrl field to given value.

### HasWebhookUrl

`func (o *UpdateAccountSlackNotificationRequest) HasWebhookUrl() bool`

HasWebhookUrl returns a boolean if a field has been set.

### GetEvents

`func (o *UpdateAccountSlackNotificationRequest) GetEvents() []SlackNotificationEvent`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *UpdateAccountSlackNotificationRequest) GetEventsOk() (*[]SlackNotificationEvent, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *UpdateAccountSlackNotificationRequest) SetEvents(v []SlackNotificationEvent)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *UpdateAccountSlackNotificationRequest) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetMessages

`func (o *UpdateAccountSlackNotificationRequest) GetMessages() map[string]string`

GetMessages returns the Messages field if non-nil, zero value otherwise.

### GetMessagesOk

`func (o *UpdateAccountSlackNotificationRequest) GetMessagesOk() (*map[string]string, bool)`

GetMessagesOk returns a tuple with the Messages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessages

`func (o *UpdateAccountSlackNotificationRequest) SetMessages(v map[string]string)`

SetMessages sets Messages field to given value.

### HasMessages

`func (o *UpdateAccountSlackNotificationRequest) HasMessages() bool`

HasMessages returns a boolean if a field has been set.

### GetIncludeLinks

`func (o *UpdateAccountSlackNotificationRequest) GetIncludeLinks() bool`

GetIncludeLinks returns the IncludeLinks field if non-nil, zero value otherwise.

### GetIncludeLinksOk

`func (o *UpdateAccountSlackNotificationRequest) GetIncludeLinksOk() (*bool, bool)`

GetIncludeLinksOk returns a tuple with the IncludeLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeLinks

`func (o *UpdateAccountSlackNotificationRequest) SetIncludeLinks(v bool)`

SetIncludeLinks sets IncludeLinks field to given value.

### HasIncludeLinks

`func (o *UpdateAccountSlackNotificationRequest) HasIncludeLinks() bool`

HasIncludeLinks returns a boolean if a field has been set.

### GetSubmissionType

`func (o *UpdateAccountSlackNotificationRequest) GetSubmissionType() SlackNotificationSubmissionType`

GetSubmissionType returns the SubmissionType field if non-nil, zero value otherwise.

### GetSubmissionTypeOk

`func (o *UpdateAccountSlackNotificationRequest) GetSubmissionTypeOk() (*SlackNotificationSubmissionType, bool)`

GetSubmissionTypeOk returns a tuple with the SubmissionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmissionType

`func (o *UpdateAccountSlackNotificationRequest) SetSubmissionType(v SlackNotificationSubmissionType)`

SetSubmissionType sets SubmissionType field to given value.

### HasSubmissionType

`func (o *UpdateAccountSlackNotificationRequest) HasSubmissionType() bool`

HasSubmissionType returns a boolean if a field has been set.

### GetFailureNotificationsEnabled

`func (o *UpdateAccountSlackNotificationRequest) GetFailureNotificationsEnabled() bool`

GetFailureNotificationsEnabled returns the FailureNotificationsEnabled field if non-nil, zero value otherwise.

### GetFailureNotificationsEnabledOk

`func (o *UpdateAccountSlackNotificationRequest) GetFailureNotificationsEnabledOk() (*bool, bool)`

GetFailureNotificationsEnabledOk returns a tuple with the FailureNotificationsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureNotificationsEnabled

`func (o *UpdateAccountSlackNotificationRequest) SetFailureNotificationsEnabled(v bool)`

SetFailureNotificationsEnabled sets FailureNotificationsEnabled field to given value.

### HasFailureNotificationsEnabled

`func (o *UpdateAccountSlackNotificationRequest) HasFailureNotificationsEnabled() bool`

HasFailureNotificationsEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


