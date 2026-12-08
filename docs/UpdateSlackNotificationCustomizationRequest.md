# UpdateSlackNotificationCustomizationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Whether it posts messages. DocSpring turns a Slack notification off after 3 days of failed messages, or straight away when Slack says its webhook no longer works, such as when the channel was archived or the webhook removed. | [optional] 
**Events** | Pointer to [**[]SlackNotificationEvent**](SlackNotificationEvent.md) | The events it posts a message for. Each one is posted when a webhook for the same event would be sent. A new Slack notification posts for `submission.processed` only. | [optional] 
**Messages** | Pointer to **map[string]string** | Your own message for any of the events, by event name, such as `{"submission.failed": "{{ template.name }} failed: {{ submission.error }}"}`. An event without one posts its default message. Each message is a Liquid template with the variables `account.name`, `template.name`, `template.id`, `template.url`, `submission.id`, `submission.url`, `submission.document` ("PDF" or "Word document"), `submission.error` (why a submission failed), `event.name`, the submission's values as `data.&lt;field name&gt;` (`data["field name"]` for a name with spaces) and its metadata as `metadata.&lt;key&gt;`. A signature request's events also have `signer.name`, `signer.email` and `signer.description`, such as "Ada Lovelace (ada@example.com)". The text is Slack's mrkdwn, so it can use `*bold*` and `&lt;url|text&gt;` links. Every value a variable prints is escaped, so it shows as text and never as a mention or a link. Sending `messages` replaces all of them. | [optional] 
**IncludeLinks** | Pointer to **bool** | Whether each message has links under it to the submission in the dashboard, and to its files once they're generated. True for a new Slack notification. | [optional] 
**SubmissionType** | Pointer to [**SlackNotificationSubmissionType**](SlackNotificationSubmissionType.md) | Which submissions post messages: `live`, `test` or `all`. A new Slack notification posts for `live` submissions. | [optional] 

## Methods

### NewUpdateSlackNotificationCustomizationRequest

`func NewUpdateSlackNotificationCustomizationRequest() *UpdateSlackNotificationCustomizationRequest`

NewUpdateSlackNotificationCustomizationRequest instantiates a new UpdateSlackNotificationCustomizationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateSlackNotificationCustomizationRequestWithDefaults

`func NewUpdateSlackNotificationCustomizationRequestWithDefaults() *UpdateSlackNotificationCustomizationRequest`

NewUpdateSlackNotificationCustomizationRequestWithDefaults instantiates a new UpdateSlackNotificationCustomizationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *UpdateSlackNotificationCustomizationRequest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UpdateSlackNotificationCustomizationRequest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UpdateSlackNotificationCustomizationRequest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UpdateSlackNotificationCustomizationRequest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetEvents

`func (o *UpdateSlackNotificationCustomizationRequest) GetEvents() []SlackNotificationEvent`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *UpdateSlackNotificationCustomizationRequest) GetEventsOk() (*[]SlackNotificationEvent, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *UpdateSlackNotificationCustomizationRequest) SetEvents(v []SlackNotificationEvent)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *UpdateSlackNotificationCustomizationRequest) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetMessages

`func (o *UpdateSlackNotificationCustomizationRequest) GetMessages() map[string]string`

GetMessages returns the Messages field if non-nil, zero value otherwise.

### GetMessagesOk

`func (o *UpdateSlackNotificationCustomizationRequest) GetMessagesOk() (*map[string]string, bool)`

GetMessagesOk returns a tuple with the Messages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessages

`func (o *UpdateSlackNotificationCustomizationRequest) SetMessages(v map[string]string)`

SetMessages sets Messages field to given value.

### HasMessages

`func (o *UpdateSlackNotificationCustomizationRequest) HasMessages() bool`

HasMessages returns a boolean if a field has been set.

### GetIncludeLinks

`func (o *UpdateSlackNotificationCustomizationRequest) GetIncludeLinks() bool`

GetIncludeLinks returns the IncludeLinks field if non-nil, zero value otherwise.

### GetIncludeLinksOk

`func (o *UpdateSlackNotificationCustomizationRequest) GetIncludeLinksOk() (*bool, bool)`

GetIncludeLinksOk returns a tuple with the IncludeLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeLinks

`func (o *UpdateSlackNotificationCustomizationRequest) SetIncludeLinks(v bool)`

SetIncludeLinks sets IncludeLinks field to given value.

### HasIncludeLinks

`func (o *UpdateSlackNotificationCustomizationRequest) HasIncludeLinks() bool`

HasIncludeLinks returns a boolean if a field has been set.

### GetSubmissionType

`func (o *UpdateSlackNotificationCustomizationRequest) GetSubmissionType() SlackNotificationSubmissionType`

GetSubmissionType returns the SubmissionType field if non-nil, zero value otherwise.

### GetSubmissionTypeOk

`func (o *UpdateSlackNotificationCustomizationRequest) GetSubmissionTypeOk() (*SlackNotificationSubmissionType, bool)`

GetSubmissionTypeOk returns a tuple with the SubmissionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmissionType

`func (o *UpdateSlackNotificationCustomizationRequest) SetSubmissionType(v SlackNotificationSubmissionType)`

SetSubmissionType sets SubmissionType field to given value.

### HasSubmissionType

`func (o *UpdateSlackNotificationCustomizationRequest) HasSubmissionType() bool`

HasSubmissionType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


