<template>
  <div>
   <UserGreet name="Seth" babyface="Cody Rhodes" /> 
   <UserGreet name="El Grande " babyface="CM Punk"/> 
   <UserGreet name="JC Mateo" babyface="Sami Uso" />
   <UserGreet :name="name" :babyface="Industry" />  
  </div>
</template>

<script>
import UserGreet from './components/UserGreet.vue'

export default {
  name: 'App',
  components: { 
    UserGreet,

  },
  data () {
    return{
      name: 'Logan Paul',
      Industry: 'WWe'
    }
  }
}
</script>

<style>
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  text-align: center;
  color: #2c3e50;
  margin-top: 60px;
}
</style>
