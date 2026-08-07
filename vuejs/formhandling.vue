<template>
  <form @submit.prevent="submitForm">
    <div>
      <pre>{{ JSON.stringify(formValue, null, 2) }}</pre>

      <label for="name">Name</label>
      <input type="text" id="name" v-model.trim.lazy="formValue.name" />

      <label for="profile">Profile Summary</label>
      <textarea id="profile" v-model="formValue.profileSummary"></textarea>

      <hr />

      <label for="age">Age</label>
      <input
        @keyup.enter="submitForm"
        type="number"
        id="age"
        v-model="formValue.age"
      />

      <hr />

      <label for="country">Country</label>
      <select id="country" v-model="formValue.country">
        <option value="">Select a country</option>
        <option value="Kenya">Kenya</option>
        <option value="Uganda">Uganda</option>
        <option value="Tanzania">Tanzania</option>
        <option value="Burundi">Burundi</option>
        <option value="Rwanda">Rwanda</option>
      </select>

      <label for="joblocation">Job Location</label>
      <select id="joblocation" multiple v-model="formValue.joblocation">
        <option value="Kenya">Kenya</option>
        <option value="Uganda">Uganda</option>
        <option value="Tanzania">Tanzania</option>
        <option value="Burundi">Burundi</option>
        <option value="Rwanda">Rwanda</option>
      </select>

      <input
        type="checkbox"
        id="remotework"
        v-model="formValue.remoteWork"
        true-value="yes"
        false-value="no"
      />
      <label for="remotework">Open for remote work</label>

      <div>
        <label>Skill Set</label>
        <input type="checkbox" id="html" value="html" v-model="formValue.skillSet" />
        <label for="html">HTML</label>

        <input type="checkbox" id="css" value="css" v-model="formValue.skillSet" />
        <label for="css">CSS</label>

        <input type="checkbox" id="javascript" value="javascript" v-model="formValue.skillSet" />
        <label for="javascript">JavaScript</label>
      </div>

      <div>
        <label>Years of Experience</label>

        <input
          type="radio"
          id="exp-0-2"
          value="0-2"
          v-model="formValue.yearsOfExperience"
        />
        <label for="exp-0-2">0-2</label>

        <input
          type="radio"
          id="exp-3-5"
          value="3-5"
          v-model="formValue.yearsOfExperience"
        />
        <label for="exp-3-5">3-5</label>

        <input
          type="radio"
          id="exp-6-10"
          value="6-10"
          v-model="formValue.yearsOfExperience"
        />
        <label for="exp-6-10">6-10</label>

        <input
          type="radio"
          id="exp-10plus"
          value="10+"
          v-model="formValue.yearsOfExperience"
        />
        <label for="exp-10plus">10+</label>
      </div>

      <hr />
      <button type="submit">Submit</button>
    </div>
  </form>
</template>

<script>
export default {
  name: "App",
  data() {
    return {
      formValue: {
        name: "",
        profileSummary: "",
        country: "",
        joblocation: [],
        remoteWork: "no",
        skillSet: [],
        yearsOfExperience: "",
        age: null,
      },
    };
  },
  methods: {
    submitForm() {
      console.log("Form Value", this.formValue);
      alert("Form submitted! Check console for data.");
    },
  },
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

label {
  font-weight: bold;
  display: block;
  margin-top: 10px;
}

input + label,
input[type="radio"] + label,
input[type="checkbox"] + label {
  display: inline-block;
  margin-left: 5px;
  margin-right: 20px;
}

input[type="text"],
textarea,
select {
  display: block;
  width: 400px;
  padding: 6px 12px;
  font-size: 14px;
  margin-bottom: 10px;
  color: #555;
  background-color: #fff;
}
</style>
