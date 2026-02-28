
# CreateVATRuleRequest


## Properties

Name | Type
------------ | -------------
`productId` | string
`paymentMethodType` | string
`vatPercent` | number

## Example

```typescript
import type { CreateVATRuleRequest } from ''

// TODO: Update the object below with actual values
const example = {
  "productId": null,
  "paymentMethodType": null,
  "vatPercent": null,
} satisfies CreateVATRuleRequest

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateVATRuleRequest
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


