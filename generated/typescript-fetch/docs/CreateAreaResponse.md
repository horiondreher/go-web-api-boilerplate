
# CreateAreaResponse


## Properties

Name | Type
------------ | -------------
`id` | string
`name` | string
`city` | string
`polygon` | [Array&lt;DeliveryZonePoint&gt;](DeliveryZonePoint.md)

## Example

```typescript
import type { CreateAreaResponse } from ''

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "name": null,
  "city": null,
  "polygon": null,
} satisfies CreateAreaResponse

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateAreaResponse
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


