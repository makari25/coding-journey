<template>
  <h2>Options - {{ o_firstName }} {{ o_lastName }} a.k.a {{ o_heroName }}</h2>
  <h2>Options - {{ greetHero }}</h2>
  
  <h2>Composition - {{ c_firstName }}</h2>
    <h2>Composition - {{ greet }}</h2>

    <h2>Composition - {{ c_firstName }} {{ c_lastName }} a.k.a {{ c_heroName }}</h2>
    <h2>Composition - {{ greetHero }}</h2>
    <h2>Composition {{ state.firstName }}  {{ state.lastName }}  {{ state.heroName }} </h2>
</template>

<script>
import{ ref, reactive } from 'vue'
export default { 
      name: 'UserData',
      setup() {
        const c_firstName = ref('J Balvin')
        const c_lastName = ref('Nicky Jam')
        const c_heroName = ref('David Guetta')
        
        c_firstName.value = 'Diana'
       const greet = 'Hello ${c_firstName.value}'
       const greetHero = 'Hello${c_firstName.value} ${c_lastName.value} a.k.a ${c_heroName.value}';

       
       const state = reactive({
            firstName: 'Bayley',
            lastName: 'The Rock',
            heroName: 'Gunther',
        })
        const reactiveGreetHero = 'Hello ${state.firstName} ${state.lastName} a.k.a ${state.heroName}';
       
       const isLoggedIn = ref(false)
       const isLoggedInReactive = reactive({
            value: false
       })

        return {
            c_firstName ,
            c_lastName,
            c_heroName,
            greet,
            greetHero,
            state,
            reactiveGreetHero,
            isLoggedIn,
            isLoggedInReactive,
        } 
      },
    data() {
        return {
            o_firstName: 'Ed Sherean',
             o_lastName: 'Camila cabello',
              o_heroName: 'Lil uzi',
        }
    }
}
</script>

<style>

</style>