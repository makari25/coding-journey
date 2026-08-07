<template>
  <div id="app">
    <div v-for="name in names" :key="name">
      <h2>{{ name }}</h2>
      <input placeholder="Last name" />
      <hr />
    </div>

    <!-- One shuffle button outside the loop -->
    <button @click="shuffle">Shuffle</button>
  </div>
</template>

<script>
import _ from "lodash";

export default {
  name: 'App',
  data() {
    return {
      names: ["Bruce", "Clark", "Diana"],
    };
  },
  methods: {
    shuffle() {
      console.log("Before shuffle:", this.names);
      this.names = _.shuffle(this.names);
      console.log("After shuffle:", this.names);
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
