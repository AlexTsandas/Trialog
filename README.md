# Trialog

### Three voices. One conversation.

Trialog is a full-stack, real-time messaging platform that brings human communication and artificial intelligence into the same conversation.

Users can communicate through private and group chats, share media, make voice and video calls, and collaborate with a shared AI assistant directly inside their conversations.

Unlike traditional AI chat applications, Trialog allows multiple users to interact with the same AI assistant while maintaining shared conversation context.

> 🚧 **Status:** In development

## Features

- Real-time private and group messaging
- Voice and video calls
- File, photo, and link sharing
- Online status, typing indicators, and read receipts
- Shared AI assistant accessible through `@AI`
- Private AI conversations
- AI conversation history and memory using RAG

## Tech Stack

| Category   | Technologies                           |
| ---------- | -------------------------------------- |
| Frontend   | React, TypeScript, Vite                |
| Backend    | Go, Gin                                |
| Database   | PostgreSQL, pgx                        |
| Real-time  | WebSockets, WebRTC                     |
| AI         | OpenAI API, Vector Stores, File Search |
| DevOps     | Docker, Caddy, GitHub Actions          |
| Deployment | Oracle Cloud                           |
| Monitoring | Prometheus, Grafana                    |

## Project Goal

Build a production-oriented messaging application while exploring real-time communication, backend architecture, AI integration, and cloud infrastructure.


## Progress

This is my first time building authentication with Go and PostgreSQL.
I've connected the Go backend to PostgreSQL and implemented email signup
with verification, password login, and password reset. The backend issues
access tokens for protected routes, rotates refresh tokens, and revokes
sessions on logout. I verified these flows in Postman.

### Google and GitHub sign-in

I've added signup and sign-in with Google and GitHub. New users choose a
unique Trialog username before getting a session. Returning users sign in
to their existing account. Both providers use the same session flow as
email and password.

I tested first-time signup and repeat sign-in with both providers in the
browser. I also confirmed that Trialog asks users to use their original
sign-in method when the email is already registered.

Next, I'll build the React auth screens. Signup and password reset emails
use a test inbox locally. I'll switch delivery to each user's email when
Trialog moves outside localhost.
