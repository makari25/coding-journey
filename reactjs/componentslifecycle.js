import React from 'react';
import PropTypes from 'prop-types';
import logo from './logo.svg';
import './App.css';

class App extends React.Component {
	constructor(props) {
		super(props);
		
		this.state = {
			data: 0
		}
		this.setNewNumber = this.setNewNumber.bind(this);
	}
	setNewNumber() {
		this.setState({data: this.state.data + 4});
		
	}
	
  render() {
    return (
      <div>
        <button onClick = {this.setNewNumber}>INCREAMENT</button>
		<content myNumber = {this.state.data }/>
      </div>
    );
  }
}
class Content extends React.Component {
	componentWillMount() {
		console.log('component WILL MOUNT!');
	}
	componentDidMount() {
		console.log('component DID MOUNT!');
	}
	componentWillReceiveProps(newProps) {
		console.log('component WILL RECEIVE PROPS!');
	}
	shouldComponentUpdate(newProps, newState) {
		return true;
	}
	componentWillUpdate(nextProps, nextState) {
		console.log('component WILL UPDATE!')
	}
	componentDidUpdate(prevProps, prevState) {
		console.log('component DID UPDATE!')
	}
	render() {
		return (
		 <div>
		    <h3>this.props.myNumber</h3>
		 </div>
		);
	}	
}

export default App;
