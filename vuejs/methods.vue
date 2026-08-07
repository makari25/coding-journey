<template>
<div>
<h2>{{2 + 3 + 5}}</h2>
<h2>add method - {{add(11,6,7) }}</h2>
<h2>add method - {{add(87,45,2) }}</h2>
<h2>multiply method - {{multiply(14) }}</h2>

</div>
</template>
<script>
export default {
  name: 'App',
  data () {
    return{
     baseMultiplier: 5
    }
  },
methods: {
  add(a, b, c) {
    return a + b + c
  },
  multiply(num) {
   return num * this.baseMultiplier
  }
}
};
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
