import React from 'react';
import PropTypes from 'prop-types';
import logo from './logo.svg';
import './App.css';

class App extends React.Component {
	constructor(){
		super();
		this.state = {
			count: 0
			
		};
	}
	btnClick(){
		this.setState({
			count: this.state.count + 2
		});
		
	}
  render() {
    return (
      <div>
        <h1>value : {this.state.count}</h1>
		<br />
		<button onClick = {this.btnClick.bind(this)}>Increament by 2</button>
		
      </div>
    );
  }
}


export default App;
