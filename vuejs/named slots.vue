<template>
  <div>
    <UserCard></UserCard>
    <UserCard>Card content</UserCard>
    <UserCard><h2>Card content</h2></UserCard>
    <UserCard>
      <img src="https://piscum.photos/200" />
    </UserCard>

     <UserCard>
      <template v-slot:header>
        <h3>Header</h3>
      </template>
      <template v-slot:default>
            <img src="https://piscum.photos/200" />
      </template>
      <template v-slot:footer>
        <button>View details</button>
      </template>
     </UserCard>
  </div>
</template>

<script>
import UserCard from './components/UserCard.vue'

export default {
  name: 'App',
  components: {
   UserCard
  },
  data() {
    return {
  
    }
  },
  methods:{},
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
