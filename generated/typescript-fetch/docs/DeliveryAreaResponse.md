
# DeliveryAreaResponse


## Properties

Name | Type
------------ | -------------
`id` | string
`branchId` | string
`name` | string
`city` | string
`zones` | [Array&lt;DeliveryZonePoint&gt;](DeliveryZonePoint.md)

## Example

```typescript
import type { DeliveryAreaResponse } from ''

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "branchId": null,
  "name": null,
  "city": null,
  "zones": null,
} satisfies DeliveryAreaResponse

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as DeliveryAreaResponse
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


