package com.aideploy.demo;

import org.springframework.data.redis.core.StringRedisTemplate;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.time.Duration;
import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/api")
public class DemoController {
    private final JdbcTemplate jdbc;
    private final StringRedisTemplate redis;

    public DemoController(JdbcTemplate jdbc, StringRedisTemplate redis) {
        this.jdbc = jdbc;
        this.redis = redis;
    }

    @GetMapping("/health")
    public Map<String, Object> health() {
        Integer database = jdbc.queryForObject("SELECT 1", Integer.class);
        redis.opsForValue().set("demo:health", "UP", Duration.ofMinutes(2));
        String cache = redis.opsForValue().get("demo:health");
        return Map.of("status", "UP", "database", database != null && database == 1 ? "UP" : "DOWN", "cache", cache);
    }

    @GetMapping("/items")
    public List<Map<String, Object>> items() {
        redis.opsForValue().increment("demo:items:requests");
        return jdbc.queryForList("SELECT id, name FROM demo_item ORDER BY id");
    }
}

