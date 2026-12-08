# UpdateSlackNotificationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **NullableString** | A name for the Slack notification, shown in the dashboard. Null shows its channel instead. | [optional] 
**Enabled** | Pointer to **bool** | Whether it posts messages. DocSpring turns a Slack notification off after 3 days of failed messages, or straight away when Slack says its webhook no longer works, such as when the channel was archived or the webhook removed. | [optional] 
**WebhookUrl** | Pointer to **string** | The webhook URL that messages are posted to: a Slack incoming webhook URL, or any public http or https URL that takes Slack's messages, such as a Mattermost incoming webhook or a Discord webhook URL that ends in `/slack`. Anyone who has the URL can post to the channel, so it's never returned. Sending another URL makes the notification post there instead, and `channel` becomes null. | [optional] 
**Events** | Pointer to [**[]SlackNotificationEvent**](SlackNotificationEvent.md) | The events it posts a message for. Each one is posted when a webhook for the same event would be sent. A new Slack notification posts for `submission.processed` only. | [optional] 
**Messages** | Pointer to **map[string]string** | Your own message for any of the events, by event name, such as `{"submission.failed": "{{ template.name }} failed: {{ submission.error }}"}`. An event without one posts its default message. Each message is a Liquid template with the variables `account.name`, `template.name`, `template.id`, `template.url`, `submission.id`, `submission.url`, `submission.document` ("PDF" or "Word document"), `submission.error` (why a submission failed), `event.name`, the submission's values as `data.&lt;field name&gt;` (`data["field name"]` for a name with spaces) and its metadata as `metadata.&lt;key&gt;`. A signature request's events also have `signer.name`, `signer.email` and `signer.description`, such as "Ada Lovelace (ada@example.com)". The text is Slack's mrkdwn, so it can use `*bold*` and `&lt;url|text&gt;` links. Every value a variable prints is escaped, so it shows as text and never as a mention or a link. Sending `messages` replaces all of them. | [optional] 
**IncludeLinks** | Pointer to **bool** | Whether each message has links under it to the submission in the dashboard, and to its files once they're generated. True for a new Slack notification. | [optional] 
**SubmissionType** | Pointer to [**SlackNotificationSubmissionType**](SlackNotificationSubmissionType.md) | Which submissions post messages: `live`, `test` or `all`. A new Slack notification posts for `live` submissions. | [optional] 
**FailureNotificationsEnabled** | Pointer to **bool** | Whether the account's owner gets an email when the Slack notification's messages keep failing. | [optional] 

## Methods

### NewUpdateSlackNotificationRequest

`func NewUpdateSlackNotificationRequest() *UpdateSlackNotificationRequest`

NewUpdateSlackNotificationRequest instantiates a new UpdateSlackNotificationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateSlackNotificationRequestWithDefaults

`func NewUpdateSlackNotificationRequestWithDefaults() *UpdateSlackNotificationRequest`

NewUpdateSlackNotificationRequestWithDefaults instantiates a new UpdateSlackNotificationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *UpdateSlackNotificationRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateSlackNotificationRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateSlackNotificationRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateSlackNotificationRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *UpdateSlackNotificationRequest) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *UpdateSlackNotificationRequest) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetEnabled

`func (o *UpdateSlackNotificationRequest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UpdateSlackNotificationRequest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UpdateSlackNotificationRequest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UpdateSlackNotificationRequest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetWebhookUrl

`func (o *UpdateSlackNotificationRequest) GetWebhookUrl() string`

GetWebhookUrl returns the WebhookUrl field if non-nil, zero value otherwise.

### GetWebhookUrlOk

`func (o *UpdateSlackNotificationRequest) GetWebhookUrlOk() (*string, bool)`

GetWebhookUrlOk returns a tuple with the WebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookUrl

`func (o *UpdateSlackNotificationRequest) SetWebhookUrl(v string)`

SetWebhookUrl sets WebhookUrl field to given value.

### HasWebhookUrl

`func (o *UpdateSlackNotificationRequest) HasWebhookUrl() bool`

HasWebhookUrl returns a boolean if a field has been set.

### GetEvents

`func (o *UpdateSlackNotificationRequest) GetEvents() []SlackNotificationEvent`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *UpdateSlackNotificationRequest) GetEventsOk() (*[]SlackNotificationEvent, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *UpdateSlackNotificationRequest) SetEvents(v []SlackNotificationEvent)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *UpdateSlackNotificationRequest) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetMessages

`func (o *UpdateSlackNotificationRequest) GetMessages() map[string]string`

GetMessages returns the Messages field if non-nil, zero value otherwise.

### GetMessagesOk

`func (o *UpdateSlackNotificationRequest) GetMessagesOk() (*map[string]string, bool)`

GetMessagesOk returns a tuple with the Messages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessages

`func (o *UpdateSlackNotificationRequest) SetMessages(v map[string]string)`

SetMessages sets Messages field to given value.

### HasMessages

`func (o *UpdateSlackNotificationRequest) HasMessages() bool`

HasMessages returns a boolean if a field has been set.

### GetIncludeLinks

`func (o *UpdateSlackNotificationRequest) GetIncludeLinks() bool`

GetIncludeLinks returns the IncludeLinks field if non-nil, zero value otherwise.

### GetIncludeLinksOk

`func (o *UpdateSlackNotificationRequest) GetIncludeLinksOk() (*bool, bool)`

GetIncludeLinksOk returns a tuple with the IncludeLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeLinks

`func (o *UpdateSlackNotificationRequest) SetIncludeLinks(v bool)`

SetIncludeLinks sets IncludeLinks field to given value.

### HasIncludeLinks

`func (o *UpdateSlackNotificationRequest) HasIncludeLinks() bool`

HasIncludeLinks returns a boolean if a field has been set.

### GetSubmissionType

`func (o *UpdateSlackNotificationRequest) GetSubmissionType() SlackNotificationSubmissionType`

GetSubmissionType returns the SubmissionType field if non-nil, zero value otherwise.

### GetSubmissionTypeOk

`func (o *UpdateSlackNotificationRequest) GetSubmissionTypeOk() (*SlackNotificationSubmissionType, bool)`

GetSubmissionTypeOk returns a tuple with the SubmissionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmissionType

`func (o *UpdateSlackNotificationRequest) SetSubmissionType(v SlackNotificationSubmissionType)`

SetSubmissionType sets SubmissionType field to given value.

### HasSubmissionType

`func (o *UpdateSlackNotificationRequest) HasSubmissionType() bool`

HasSubmissionType returns a boolean if a field has been set.

### GetFailureNotificationsEnabled

`func (o *UpdateSlackNotificationRequest) GetFailureNotificationsEnabled() bool`

GetFailureNotificationsEnabled returns the FailureNotificationsEnabled field if non-nil, zero value otherwise.

### GetFailureNotificationsEnabledOk

`func (o *UpdateSlackNotificationRequest) GetFailureNotificationsEnabledOk() (*bool, bool)`

GetFailureNotificationsEnabledOk returns a tuple with the FailureNotificationsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureNotificationsEnabled

`func (o *UpdateSlackNotificationRequest) SetFailureNotificationsEnabled(v bool)`

SetFailureNotificationsEnabled sets FailureNotificationsEnabled field to given value.

### HasFailureNotificationsEnabled

`func (o *UpdateSlackNotificationRequest) HasFailureNotificationsEnabled() bool`

HasFailureNotificationsEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


