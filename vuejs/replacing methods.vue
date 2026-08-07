<template>
  <div>
    <h2>{{ name }}</h2>
    <button @click="setName">Change name</button>

    <h2>{{ count }}</h2>
    <button @click="incrementCount">Increment</button>

    <h2>{{first }} {{ last }}</h2>
    <button @click="changeHero">Change Hero</button>
  </div>
</template>

<script>
import { ref, reactive, toRefs} from 'vue'
export default {
     name: 'UserMethods',
     setup() {
          const count =ref(0)
          const state = reactive({
            first:'jey',
            last: 'Uso'
          })
          function incrementCount() {
            count.value++
          }
          function changeHero() {
            state.first = 'Randy'
            state.last = 'Orton'
          }
          return{
            count,
            incrementCount,
            ...toRefs(state),
            changeHero
          }
     },
     data() {
        return{
         name:'Logan Paul',
        }
     },
     methods:{
        setName() {
            this.name = 'Honorary Uce'
        }
     }
}
</script>

<style>

</style>