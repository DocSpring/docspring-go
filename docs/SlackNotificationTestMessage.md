# SlackNotificationTestMessage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | **NullableString** | The Slack channel and workspace the test message was posted to, such as "#errors in Acme". Null for a Slack notification that was given a webhook URL. | 

## Methods

### NewSlackNotificationTestMessage

`func NewSlackNotificationTestMessage(channel NullableString, ) *SlackNotificationTestMessage`

NewSlackNotificationTestMessage instantiates a new SlackNotificationTestMessage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSlackNotificationTestMessageWithDefaults

`func NewSlackNotificationTestMessageWithDefaults() *SlackNotificationTestMessage`

NewSlackNotificationTestMessageWithDefaults instantiates a new SlackNotificationTestMessage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *SlackNotificationTestMessage) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *SlackNotificationTestMessage) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *SlackNotificationTestMessage) SetChannel(v string)`

SetChannel sets Channel field to given value.


### SetChannelNil

`func (o *SlackNotificationTestMessage) SetChannelNil(b bool)`

 SetChannelNil sets the value for Channel to be an explicit nil

### UnsetChannel
`func (o *SlackNotificationTestMessage) UnsetChannel()`

UnsetChannel ensures that no value is present for Channel, not even an explicit nil

[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


