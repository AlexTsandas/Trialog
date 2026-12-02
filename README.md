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

I've registered a Google OAuth client for local development. Next, I'm
connecting it to the Go backend, then adding GitHub sign-in and building
the React authentication screens.

## Google sign-in (planned)

The Go backend will exchange Google's one-time authorization code and verify
the signed ID token. Returning users will start a normal Trialog session.
New users will choose a unique username before Trialog creates their account.
If they leave early, they can resume while their pending signup is still valid.