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

### Google sign-in

I've added the Go routes for Google signup and sign-in. New users choose
a unique Trialog username before getting a session. Returning users sign
in to their existing account. Each email has one sign-in method.

I verified that Go could exchange the authorization code and validate
Google's ID token. Next, I'll test first-time signup, repeat sign-in, and
session refresh, then add GitHub sign-in and build the React auth screens.
