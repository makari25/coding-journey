<template>
  <h2>Options - {{ o_firstName }}</h2>
   <h2>Composition - {{ c_firstName }}</h2>
    <h2>Composition - {{ greet }}</h2>
</template>

<script>
import{ ref } from 'vue'
export default {
      name: 'UserData',
      setup() {
        const c_firstName = ref('J Balvin')
        c_firstName.value = 'Dirty Diana'
        const greet = 'Hello ${c_firstName.value}'
        console.log('c_firstName', c_firstName)
        return {
            c_firstName,
            greet,
        }
      },
      data() {
        return {
            o_firstName: 'Ed Sherean',
        }
      }
}
</script>

<style>

</style>