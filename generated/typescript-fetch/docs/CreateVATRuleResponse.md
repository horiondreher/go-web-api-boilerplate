
# CreateVATRuleResponse


## Properties

Name | Type
------------ | -------------
`id` | string
`merchantId` | string
`productId` | string
`paymentMethodType` | string
`vatPercent` | number
`createdAt` | Date

## Example

```typescript
import type { CreateVATRuleResponse } from ''

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "merchantId": null,
  "productId": null,
  "paymentMethodType": null,
  "vatPercent": null,
  "createdAt": null,
} satisfies CreateVATRuleResponse

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateVATRuleResponse
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


