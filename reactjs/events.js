import React from 'react';
import PropTypes from 'prop-types';
import logo from './logo.svg';
import './App.css';

class App extends React.Component {
	btnClick() {
		alert("Button Clicked...");
	}
  render() {
    return (
      <div>
        <p> here is a button</p>
		<button onClick={this.btnClick}>Click here</button>
      </div>
    );
  }
}


export default App;
