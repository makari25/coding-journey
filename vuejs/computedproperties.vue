<template>
  <div>
    <h2>Fullname- {{firstName}} {{lastName}}</h2>
    <h2>Computed fullname - {{fullName}}</h2>
    <button @click="addItem">Add item</button>
    <h2>Total - {{items.reduce((total, curr) => (total + curr.price), 0)}}</h2>
    <h2>Computed Total- {{total}}</h2>
    
    <!-- Display items -->
    <div v-for="item in items" :key="item.id">
      <h3>{{item.title}} - ${{item.price}}</h3>
    </div>
  </div>
</template>

<script>
export default {
  name: 'App',
  data() {
    return {
      firstName: 'RATED R',
      lastName: 'INEVITABLE',
      items: [
        {
          id: 1,
          title: 'phone',
          price: 67805,
        },
        {
          id: 2,
          title: 'tv',
          price: 60000,
        },
        {
          id: 3,
          title: 'laptop',
          price: 136000,
        }
      ]
    }
  },
  methods: {
    addItem() {
      const newId = this.items.length + 1
      this.items.push({
        id: newId,
        title: 'keyboard',
        price: 50
      })
    }
  },
  computed: {
    fullName() {
      return `${this.firstName} ${this.lastName}`
    },
    total() {
      return this.items.reduce((sum, item) => sum + item.price, 0)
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
  margin: 10px;
  padding: 8px 16px;
  cursor: pointer;
}
</style>