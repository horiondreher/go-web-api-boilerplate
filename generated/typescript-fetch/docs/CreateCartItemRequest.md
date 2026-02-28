
# CreateCartItemRequest


## Properties

Name | Type
------------ | -------------
`sessionId` | string
`productId` | string
`quantity` | number
`vatPercent` | number
`note` | string
`prescriptionRef` | string

## Example

```typescript
import type { CreateCartItemRequest } from ''

// TODO: Update the object below with actual values
const example = {
  "sessionId": null,
  "productId": null,
  "quantity": null,
  "vatPercent": null,
  "note": null,
  "prescriptionRef": null,
} satisfies CreateCartItemRequest

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateCartItemRequest
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


