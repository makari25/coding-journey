<template>
  <div id="app">
    <!-- Simple names -->
    <h2 v-for="(name, index) in names" :key="name">{{ index }} - {{ name }}</h2>

    <!-- Full names -->
    <h2 v-for="name in fullNames" :key="name.first">
      {{ name.first }} {{ name.last }}
    </h2>

    <!-- Actors and their movies -->
    <div v-for="actor in actors" :key="actor.name">
      <h2>{{ actor.name }}</h2>
      <ul>
        <li v-for="movie in actor.movies" :key="movie">{{ movie }}</li>
      </ul>
    </div>

    <!-- Object iteration (myInfo) -->
    <div>
      <h3 v-for="(value, key) in myInfo" :key="key">
        {{ key }}: {{ value }}
      </h3>
    </div>
  </div>
</template>

<script>
export default {
  name: 'App',
  data() {
    return {
      names: ['Bruce', 'Clark', 'Diana'],
      fullNames: [
        { first: 'bruce', last: 'wayne' },
        { first: 'clark', last: 'kent' },
        { first: 'princess', last: 'diana' }
      ],
      actors: [
        {
          name: 'Christian Bale',
          movies: ['Batman', 'The Prestige']
        },
        {
          name: 'Di Caprio',
          movies: ['Titanic', 'Inception']
        }
      ],
      myInfo: {
        name: 'vishwas',
        channel: 'codevolution',
        course: 'vue 3'
      }
    };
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
