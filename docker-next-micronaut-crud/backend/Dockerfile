# Stage 1: Build the application
FROM gradle:8-jdk21-alpine AS builder
WORKDIR /app

# Copy build files first to leverage Docker layer caching
COPY build.gradle* settings.gradle* gradle.properties* ./

# Download dependencies
RUN gradle dependencies --no-daemon

# Copy source code and build the executable fat JAR
COPY src src
RUN gradle assemble --no-daemon

# Stage 2: Create the lightweight runtime image
FROM eclipse-temurin:21-jre-alpine
WORKDIR /app

# Copy the built fat JAR from the builder stage
COPY --from=builder /app/build/libs/*-all.jar app.jar

# Expose the port configured in docker-compose
EXPOSE 5000

# Run the application
ENTRYPOINT ["java", "-jar", "app.jar"]

