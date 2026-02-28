
# CreateDeliveryAreaResponse


## Properties

Name | Type
------------ | -------------
`id` | string
`merchantId` | string
`branchId` | string
`name` | string
`city` | string
`zones` | [Array&lt;DeliveryZonePoint&gt;](DeliveryZonePoint.md)
`createdAt` | Date

## Example

```typescript
import type { CreateDeliveryAreaResponse } from ''

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "merchantId": null,
  "branchId": null,
  "name": null,
  "city": null,
  "zones": null,
  "createdAt": null,
} satisfies CreateDeliveryAreaResponse

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateDeliveryAreaResponse
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


