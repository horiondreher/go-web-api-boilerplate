
# OrderResponse


## Properties

Name | Type
------------ | -------------
`id` | string
`merchantId` | string
`cartId` | string
`status` | string
`fulfillmentType` | string
`subtotal` | number
`tax` | number
`total` | number

## Example

```typescript
import type { OrderResponse } from ''

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "merchantId": null,
  "cartId": null,
  "status": null,
  "fulfillmentType": null,
  "subtotal": null,
  "tax": null,
  "total": null,
} satisfies OrderResponse

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as OrderResponse
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


