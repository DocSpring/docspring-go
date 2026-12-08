# SlackNotificationList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]SlackNotification**](SlackNotification.md) | The items on this page. | 
**NextCursor** | **NullableString** | Pass it as `cursor` to get the next page. Null on the last page. | 

## Methods

### NewSlackNotificationList

`func NewSlackNotificationList(data []SlackNotification, nextCursor NullableString, ) *SlackNotificationList`

NewSlackNotificationList instantiates a new SlackNotificationList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSlackNotificationListWithDefaults

`func NewSlackNotificationListWithDefaults() *SlackNotificationList`

NewSlackNotificationListWithDefaults instantiates a new SlackNotificationList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *SlackNotificationList) GetData() []SlackNotification`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *SlackNotificationList) GetDataOk() (*[]SlackNotification, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *SlackNotificationList) SetData(v []SlackNotification)`

SetData sets Data field to given value.


### GetNextCursor

`func (o *SlackNotificationList) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *SlackNotificationList) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *SlackNotificationList) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.


### SetNextCursorNil

`func (o *SlackNotificationList) SetNextCursorNil(b bool)`

 SetNextCursorNil sets the value for NextCursor to be an explicit nil

### UnsetNextCursor
`func (o *SlackNotificationList) UnsetNextCursor()`

UnsetNextCursor ensures that no value is present for NextCursor, not even an explicit nil

[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


