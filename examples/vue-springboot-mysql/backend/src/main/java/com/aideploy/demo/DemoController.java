package com.aideploy.demo;

import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/api")
public class DemoController {
    private final JdbcTemplate jdbc;

    public DemoController(JdbcTemplate jdbc) {
        this.jdbc = jdbc;
    }

    @GetMapping("/health")
    public Map<String, Object> health() {
        Integer value = jdbc.queryForObject("SELECT 1", Integer.class);
        return Map.of("status", "UP", "database", value != null && value == 1 ? "UP" : "DOWN");
    }

    @GetMapping("/items")
    public List<Map<String, Object>> items() {
        return jdbc.queryForList("SELECT id, name FROM demo_item ORDER BY id");
    }
}

