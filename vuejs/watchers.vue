<template>
  <div>
    <h2>Volume Tracker (0-20)</h2>
    <h3>Current Volume - {{ volume }}</h3>
    <button @click="increaseVolume">Increase (+4)</button>
    <button @click="decreaseVolume">Decrease (-4)</button>
    <input type="text" v-model="movie"/>
    <input type="text" v-model="movieInfo.title"/>
    <input type="text" v-model="movieInfo.actor"/>
    <button @click="addMovie">Add Movie</button>
  </div>
</template>

<script>
export default {
  name: 'App',
  data() {
    return {
      volume: 0,
      movie: '',
      movieInfo: {
        title: '',
        actor: ''
      },
      movieList: ['The Dark Knight', 'Inception']
    }
  },
  methods: {
    increaseVolume() {
      if (this.volume < 20) {
        this.volume += 4
        if (this.volume > 16) {
          this.volume = 20 // Cap at 20
        }
      }
    },
    decreaseVolume() {
      if (this.volume > 0) {
        this.volume -= 4
        if (this.volume < 0) {
          this.volume = 0 // Don't go below 0
        }
      }
    },
    addMovie() {
      if (this.movie.trim()) {
        this.movieList.push(this.movie.trim())
        this.movie = ''
      }
    }
  },
  watch: {
    volume(newValue, oldValue) {
      if (newValue > oldValue && newValue >= 16) {
        alert('Listening to high volume may damage your hearing!')
      }
    },
    movie: {
      handler(newValue) {
        console.log(`Calling API with movie name = ${newValue}`)
      },
      immediate: true
    },
    movieInfo: {
      handler(newValue) {
        console.log(
          `Calling API with movie title = ${newValue.title} and actor = ${newValue.actor}`
        )
      },
      deep: true
    },
    movieList: {
      handler(newValue) {
        console.log(`Updated list ${JSON.stringify(newValue)}`)
      },
      deep: true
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

button {
  margin: 0 5px;
  padding: 5px 10px;
  cursor: pointer;
}

input {
  margin: 5px;
  padding: 5px;
}
</style>