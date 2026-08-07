<template>
  <div>
    <h2>{{ firstName }} {{lastName }}</h2>
    <h2>{{ fname }} {{ lname }}</h2>
  </div>
</template>

<script>
import {reactive, toRefs} from 'vue'
export default {
            name:'DemoOne',
setup(){
    const state= reactive ({
        firstName: 'Lil Wayne',
        latsName: 'French Montana',
    })
    setTimeout(() => {
        state.firstName='Ron Killings'
        state.lastName='ucamnt c me'
        console.log(state)
    }, 2000);
    return toRefs(state)
},
data() {
    return{
        fname: 'Wayne',
        lname: 'Montana',
    }
}
}
</script>

<style>

</style>