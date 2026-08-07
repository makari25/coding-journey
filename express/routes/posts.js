import express from 'express';
const router = express.Router();
// You MUST include the .js extension in ES Modules
import * as postController from '../controllers/postController.js';

// GET all posts
router.get('/', postController.getPosts);

// GET single post
router.get('/:id', postController.getPost);

// CREATE post
router.post('/', postController.createPosts);

// DELETE post 
router.delete('/:id', postController.deletePost);

// UPDATE post 
router.put('/:id', postController.updatePost);

export default router;
